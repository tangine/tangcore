//ff:func feature=cli type=command control=sequence
//ff:what reportCheck — prints the check diagnostics sorted and located, then "ok" or the error that fails the command
package tangocli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// reportCheck turns the diagnostics of a check (the Funcs check's TGV-033…037/040
// among them) into its output (gateDiags): with an error-severity diagnostic
// the lines are returned as one error — Execute prints it to stderr and exits
// 1. Otherwise the lines (warnings only, or none) are written to stderr and
// "ok" to stdout.
func reportCheck(cmd *cobra.Command, diags diag.List) error {
	if err := gateDiags(cmd, diags); err != nil {
		return err
	}
	fmt.Fprintln(cmd.OutOrStdout(), "ok")
	return nil
}
