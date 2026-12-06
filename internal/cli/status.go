package cli

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"github.com/MarkOne-dev/pkt-git/internal/cli/ui"
	"github.com/MarkOne-dev/pkt-git/internal/codec"
	"github.com/MarkOne-dev/pkt-git/internal/gitx"
	"github.com/MarkOne-dev/pkt-git/internal/snapshot"
	"github.com/MarkOne-dev/pkt-git/internal/topology"
)

func newStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "status",
		Short:   "Show sync status of Packet Tracer binaries, snapshots, and pending network changes",
		Example: "  pkt status                # check binary/snapshot sync and pending changes vs HEAD",
		Args:    exactArgs(0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmd.OutOrStdout()

			topos, err := snapshot.FindTopologies(".")
			if err != nil {
				return err
			}
			snaps, err := snapshot.FindSnapshots(".")
			if err != nil {
				return err
			}

			projects := collectProjects(topos, snaps)
			if len(projects) == 0 {
				ui.Info(out, "no Packet Tracer topologies or snapshots found in this directory")
				return nil
			}

			repo := gitx.New(".")
			inRepo := false
			if _, topErr := repo.Toplevel(); topErr == nil {
				inRepo = true
			}

			if inRepo {
				if _, mergeErr := repo.RevParse("MERGE_HEAD"); mergeErr == nil {
					if conflicts, confErr := repo.ConflictedFiles(); confErr == nil && len(conflicts) > 0 {
						ui.Warning(out, "merge conflict in progress (%d file(s)); run 'pkt resolve' for guided details", len(conflicts))
					}
				}
			}

			for _, p := range projects {
				syncState := describeSyncState(p.pktPath, p.snapPath)
				fmt.Fprintf(out, "Project %s:\n", p.name)
				fmt.Fprintf(out, "  binary   : %s\n", displayOrNone(p.pktPath))
				fmt.Fprintf(out, "  snapshot : %s\n", displayOrNone(p.snapPath))
				fmt.Fprintf(out, "  sync     : %s\n", syncState)

				if inRepo && p.snapPath != "" {
					headDoc, headErr := loadDocFromGitOrEmpty(".", "HEAD", p.snapPath)
					currDoc, currErr := loadDocFromFile(p.snapPath)
					if headErr == nil && currErr == nil {
						report := topology.Diff(headDoc, currDoc)
						if report.IsEmpty() {
							fmt.Fprintln(out, "  changes  : clean (matches HEAD)")
						} else {
							fmt.Fprintf(out, "  changes  : %s\n", report.Summary())
						}
					}
				}
			}

			return nil
		},
	}
}

type projectPair struct {
	name     string
	pktPath  string
	snapPath string
}

func collectProjects(topos, snaps []string) []projectPair {
	byName := make(map[string]*projectPair)
	for _, t := range topos {
		stem := strings.TrimSuffix(filepath.Base(t), filepath.Ext(t))
		p := byName[stem]
		if p == nil {
			p = &projectPair{name: stem}
			byName[stem] = p
		}
		p.pktPath = filepath.ToSlash(t)
	}
	for _, s := range snaps {
		stem := filepath.Base(filepath.Dir(s))
		p := byName[stem]
		if p == nil {
			p = &projectPair{name: stem}
			byName[stem] = p
		}
		p.snapPath = filepath.ToSlash(s)
	}

	names := make([]string, 0, len(byName))
	for name := range byName {
		names = append(names, name)
	}
	sort.Strings(names)

	out := make([]projectPair, 0, len(names))
	for _, name := range names {
		out = append(out, *byName[name])
	}
	return out
}

func describeSyncState(pktPath, snapPath string) string {
	switch {
	case pktPath != "" && snapPath == "":
		return "snapshot missing (run 'pkt export')"
	case pktPath == "" && snapPath != "":
		return "binary missing (run 'pkt build')"
	case pktPath == "" && snapPath == "":
		return "empty"
	}

	pktRaw, err := os.ReadFile(pktPath)
	if err != nil {
		return fmt.Sprintf("unreadable binary (%v)", err)
	}
	pktXML, err := codec.Decode(pktRaw)
	if err != nil {
		return fmt.Sprintf("invalid binary (%v)", err)
	}
	snapXML, err := os.ReadFile(snapPath)
	if err != nil {
		return fmt.Sprintf("unreadable snapshot (%v)", err)
	}
	if bytes.Equal(pktXML, snapXML) {
		return "in sync"
	}
	return "out of sync (run 'pkt export' if PT was edited, or 'pkt build' if snapshot was edited)"
}

func displayOrNone(path string) string {
	if path == "" {
		return "(missing)"
	}
	return path
}
