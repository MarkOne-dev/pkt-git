package cli

import (
	"github.com/spf13/cobra"

	"github.com/MarkOne-dev/pkt-git/internal/cli/ui"
	"github.com/MarkOne-dev/pkt-git/internal/snapshot"
)

func newBuildCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "build [snapshot.xml|snapshot-dir] [output.pkt]",
		Aliases: []string{"pack"},
		Short:   "Build a Packet Tracer binary from a textual snapshot",
		Example: "  pkt build                                         # auto-detect single snapshot -> topologia/<name>.pkt\n" +
			"  pkt build snapshot/campus                         # rebuild topologia/campus.pkt\n" +
			"  pkt build snapshot/campus/base.snapshot.xml out.pkt",
		Args:    maxArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			snapPath, outPath, err := resolveBuildTargets(args)
			if err != nil {
				return err
			}
			result, err := snapshot.Build(snapPath, outPath)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			ui.Success(out, "built %s (%d bytes, %s)", outPath, result.Size, ui.FormatBytes(int64(result.Size)))
			return nil
		},
	}
}
