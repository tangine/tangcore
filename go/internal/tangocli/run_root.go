//ff:func feature=cli type=command control=sequence
//ff:what runRoot — bare `tango` (or `tango check`) with no subcommand prints the help text
package tangocli

import "github.com/spf13/cobra"

// runRoot handles `tango`, and the check group `tango check`, invoked with no
// subcommand: it prints that command's help text and succeeds, as cobra does
// for a non-runnable root.
func runRoot(cmd *cobra.Command, _ []string) error {
	return cmd.Help()
}
