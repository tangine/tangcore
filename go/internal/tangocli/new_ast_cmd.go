//ff:func feature=cli type=command control=sequence
//ff:what NewAstCmd — creates the tango ast subcommand
package tangocli

import "github.com/spf13/cobra"

// NewAstCmd returns the "ast" subcommand: load a .geul file and print its
// AST as indented JSON.
func NewAstCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "ast <file.geul>",
		Short: "Load a .geul file and print its AST as JSON",
		Args:  usageArgs(cobra.ExactArgs(1)),
		RunE:  runAst,
	}
}
