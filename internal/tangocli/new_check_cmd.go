//ff:func feature=cli type=command control=sequence
//ff:what NewCheckCmd — creates the tango check command group (md: TANGO documents, custom: Go host functions)
package tangocli

import "github.com/spf13/cobra"

// NewCheckCmd returns the "check" command group. It only holds subcommands:
// md (NewCheckMdCmd) checks TANGO documents, custom (NewCheckCustomCmd)
// checks Go host functions. Bare "tango check" prints its help, as the root
// does (runRoot); any other argument is an unknown command (rootArgs).
func NewCheckCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "check",
		Short: "Check TANGO documents (md) or Go host functions (custom)",
		Args:  rootArgs,
		RunE:  runRoot,
	}
	cmd.AddCommand(NewCheckMdCmd())
	cmd.AddCommand(NewCheckCustomCmd())
	return cmd
}
