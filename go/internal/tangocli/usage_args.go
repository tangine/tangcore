//ff:func feature=cli type=command control=sequence
//ff:what usageArgs — wraps a cobra positional-args validator so its failures are usage errors
package tangocli

import "github.com/spf13/cobra"

// usageArgs wraps a cobra.PositionalArgs validator (ExactArgs, RangeArgs, …)
// so that an argument-count failure is reported as a usageError (usage block
// shown, exit status 2) instead of an ordinary input error.
func usageArgs(fn cobra.PositionalArgs) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if err := fn(cmd, args); err != nil {
			return &usageError{err: err}
		}
		return nil
	}
}
