//ff:func feature=cli type=command control=sequence
//ff:what NewRootCmd — creates the tango CLI root cobra command
package tangocli

import "github.com/spf13/cobra"

// NewRootCmd returns the root cobra command for the tango CLI, with the
// check, ast, effects, gen, encode, and decode subcommands registered. Surface
// codecs are wired via registerCodecs before the tree is built. Cobra's own
// error and usage printing is silenced: Execute prints each error once and
// shows the usage block only for usage mistakes, which the root tags as
// usageError via rootArgs (unknown subcommand), flagUsageError (bad flags),
// and each subcommand's usageArgs (wrong argument count).
func NewRootCmd() *cobra.Command {
	registerCodecs()
	cmd := &cobra.Command{
		Use:           "tango",
		Short:         "TANGEUL v0.3 markdown policy DSL toolchain",
		Args:          rootArgs,
		RunE:          runRoot,
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	cmd.SetFlagErrorFunc(flagUsageError)
	cmd.AddCommand(NewCheckCmd())
	cmd.AddCommand(NewAstCmd())
	cmd.AddCommand(NewEffectsCmd())
	cmd.AddCommand(NewGenCmd())
	cmd.AddCommand(NewEncodeCmd())
	cmd.AddCommand(NewDecodeCmd())
	return cmd
}
