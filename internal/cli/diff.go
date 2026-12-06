package cli

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/MarkOne-dev/pkt-git/internal/codec"
	"github.com/MarkOne-dev/pkt-git/internal/gitx"
	"github.com/MarkOne-dev/pkt-git/internal/topology"
)

func newDiffCmd() *cobra.Command {
	var topologyOnly bool
	var configsOnly bool
	var snapFlag string

	cmd := &cobra.Command{
		Use:   "diff [ref1] [ref2]",
		Short: "Show a human-readable network diff instead of raw XML",
		Example: "  pkt diff                  # compare working snapshot against HEAD\n" +
			"  pkt diff --topology       # show only added/removed devices and cables\n" +
			"  pkt diff --configs        # show only IOS running-config changes\n" +
			"  pkt diff main HEAD        # compare two Git branches/commits",
		Args:  maxArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if topologyOnly && configsOnly {
				return usagef("diff: --topology and --configs are mutually exclusive")
			}

			snapPath, err := resolveSingleSnapshot("diff", snapFlag)
			if err != nil {
				return err
			}
			snapPath = filepath.ToSlash(normalizeSnapshotXMLPath(snapPath))

			var beforeDoc, afterDoc *topology.Document
			switch len(args) {
			case 0:
				beforeDoc, err = loadDocFromGitOrEmpty(".", "HEAD", snapPath)
				if err != nil {
					return err
				}
				afterDoc, err = loadDocFromFile(snapPath)
				if err != nil {
					return err
				}
			case 1:
				beforeDoc, err = loadDocFromSource(".", args[0], snapPath)
				if err != nil {
					return err
				}
				afterDoc, err = loadDocFromFile(snapPath)
				if err != nil {
					return err
				}
			case 2:
				beforeDoc, err = loadDocFromSource(".", args[0], snapPath)
				if err != nil {
					return err
				}
				afterDoc, err = loadDocFromSource(".", args[1], snapPath)
				if err != nil {
					return err
				}
			}

			report := topology.Diff(beforeDoc, afterDoc)
			report.Format(cmd.OutOrStdout(), topology.DiffOptions{
				TopologyOnly: topologyOnly,
				ConfigsOnly:  configsOnly,
			})
			return nil
		},
	}
	cmd.Flags().BoolVar(&topologyOnly, "topology", false, "show only device and link changes")
	cmd.Flags().BoolVar(&configsOnly, "configs", false, "show only device running-config changes")
	cmd.Flags().StringVar(&snapFlag, "snapshot", "", "snapshot XML path (auto-detected when omitted)")
	return cmd
}

func loadDocFromSource(dir, source, defaultSnapPath string) (*topology.Document, error) {
	if _, err := os.Stat(source); err == nil {
		return loadDocFromFile(source)
	}
	return loadDocFromGitOrEmpty(dir, source, defaultSnapPath)
}

func loadDocFromGitOrEmpty(dir, rev, snapPath string) (*topology.Document, error) {
	repo := gitx.New(dir)
	if _, err := repo.RevParse(rev); err != nil {
		// Unborn HEAD or missing revision when comparing default HEAD: treat as empty.
		if rev == "HEAD" {
			return &topology.Document{}, nil
		}
		return nil, err
	}
	data, err := repo.ShowFile(rev, filepath.ToSlash(snapPath))
	if err != nil {
		// File did not exist at rev yet.
		if strings.Contains(err.Error(), "exists on disk, but not in") || strings.Contains(err.Error(), "does not exist in") {
			return &topology.Document{}, nil
		}
		return nil, err
	}
	return topology.Parse(data)
}

func loadDocFromFile(path string) (*topology.Document, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	ext := strings.ToLower(filepath.Ext(path))
	if ext == ".pkt" || ext == ".pka" {
		xmlData, err := codec.Decode(raw)
		if err != nil {
			return nil, err
		}
		raw = xmlData
	}
	return topology.Parse(raw)
}
