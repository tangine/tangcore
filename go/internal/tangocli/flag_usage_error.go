//ff:func feature=cli type=command control=sequence
//ff:what flagUsageError — cobra FlagErrorFunc that marks flag-parsing failures as usage errors
package tangocli

import "github.com/spf13/cobra"

// flagUsageError is installed as the root command's FlagErrorFunc (inherited by
// every subcommand): an unknown flag, a missing flag value, or a malformed flag
// is a usage error, not an input-document error.
func flagUsageError(_ *cobra.Command, err error) error {
	return &usageError{err: err}
}
