package cli

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/MarkOne-dev/pkt-git/internal/cli/ui"
	"github.com/MarkOne-dev/pkt-git/internal/codec"
	"github.com/MarkOne-dev/pkt-git/internal/topology"
)

func newVerifyCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "verify [file.pkt]",
		Aliases: []string{"check"},
		Short:   "Verify the container round trip for a binary",
		Example: "  pkt verify                # auto-detect single .pkt/.pka and verify integrity\n" +
			"  pkt verify topologia/campus.pkt",
		Args:    maxArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			arg := ""
			if len(args) == 1 {
				arg = args[0]
			}
			target, err := resolveSingleTopology("verify", arg)
			if err != nil {
				return err
			}
			raw, err := os.ReadFile(target)
			if err != nil {
				return fmt.Errorf("verify: read %s: %w", target, err)
			}
			result, err := codec.Verify(raw)
			if err != nil {
				return fmt.Errorf("verify: %s: %w; check the producing Packet Tracer version (tested: %s)", target, err, codec.SupportedVersion)
			}
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "binary size        : %d (%s)\n", result.BinarySize, ui.FormatBytes(int64(result.BinarySize)))
			fmt.Fprintf(out, "extracted XML      : %d (%s)\n", result.XMLSize, ui.FormatBytes(int64(result.XMLSize)))
			fmt.Fprintf(out, "rebuilt binary     : %d (%s)\n", result.RebuiltSize, ui.FormatBytes(int64(result.RebuiltSize)))
			fmt.Fprintf(out, "XML is a document  : %t\n", result.XMLIsDocument)
			fmt.Fprintf(out, "XML round trip     : %t\n", result.XMLRoundTrip)
			fmt.Fprintf(out, "byte-identical     : %t\n", result.ByteIdentical)
			if !result.XMLIsDocument || !result.XMLRoundTrip {
				return errors.New("verify: XML document or round trip check failed")
			}
			if xmlData, decErr := codec.Decode(raw); decErr == nil {
				if structErr := topology.ValidateStructure(xmlData); structErr != nil {
					return fmt.Errorf("verify: %s: %w", target, structErr)
				}
			}
			ui.Success(out, "container round trip and topology structure verified")
			return nil
		},
	}
}
