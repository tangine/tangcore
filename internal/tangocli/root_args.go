//ff:func feature=cli type=command control=sequence
//ff:what rootArgs — rejects positional arguments to the bare root command (and the check group) as an unknown-command usage error
package tangocli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// rootArgs validates the positional arguments of the root command and of
// the check group (NewCheckCmd), neither of which takes any. Any argument that
// did not resolve to a subcommand is an unknown command; it is reported as a
// usageError so the root usage block is shown and tango exits with status 2.
// (Cobra's built-in check for this case runs before execution and cannot be
// classified, so the root command owns the check itself.)
func rootArgs(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return nil
	}
	return &usageError{err: fmt.Errorf("unknown command %q for %q", args[0], cmd.CommandPath())}
}
