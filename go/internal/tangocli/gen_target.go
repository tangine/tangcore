//ff:func feature=cli type=command control=selection
//ff:what genTarget — reads the required --target flag of tango gen; only "go" is accepted
package tangocli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// genTarget returns the --target (-t) value of tango gen. It is required —
// there is no silent default — and the only target is "go"; an empty or
// unknown value is a usageError (usage shown, exit status 2).
func genTarget(cmd *cobra.Command) (string, error) {
	target, err := cmd.Flags().GetString("target")
	if err != nil {
		return "", err
	}
	switch target {
	case "go":
		return target, nil
	case "":
		return "", &usageError{err: fmt.Errorf("--target is required (supported: go)")}
	default:
		return "", &usageError{err: fmt.Errorf("unknown --target %q (supported: go)", target)}
	}
}
