package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/MarkOne-dev/pkt-git/internal/cli/ui"
	"github.com/MarkOne-dev/pkt-git/internal/snapshot"
)

func newSyncCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "sync [snapshot-dir|snapshot.xml]",
		Short: "Refresh configs and metadata from a snapshot XML",
		Example: "  pkt sync                  # auto-detect single snapshot\n" +
			"  pkt sync snapshot/campus  # refresh configs/*.cfg and topology.json",
		Args:  maxArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			arg := ""
			if len(args) == 1 {
				arg = args[0]
			}
			target, err := resolveSingleSnapshot("sync", arg)
			if err != nil {
				return err
			}
			result, err := snapshot.Sync(target)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			ui.Success(out, "refreshed %s", target)
			fmt.Fprintf(out, "  XML: %d bytes (%s), devices: %d, links: %d, configs: %d\n",
				result.XMLSize, ui.FormatBytes(int64(result.XMLSize)), result.DeviceCount, result.LinkCount, result.ConfigCount)
			if len(result.Removed) > 0 {
				fmt.Fprintf(out, "  removed stale configs: %s\n", strings.Join(result.Removed, ", "))
			}
			return nil
		},
	}
}
