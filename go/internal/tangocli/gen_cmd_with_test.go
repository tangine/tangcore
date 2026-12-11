//ff:func feature=cli type=command control=sequence
//ff:what genCmdWith — a gen command with --target go and the given flags parsed, for calling runGen directly
package tangocli

import (
	"testing"

	"github.com/spf13/cobra"
)

// genCmdWith returns NewGenCmd with `--target go` and flags parsed, as cobra
// would before calling RunE.
func genCmdWith(t *testing.T, flags ...string) *cobra.Command {
	t.Helper()
	cmd := NewGenCmd()
	if err := cmd.ParseFlags(append([]string{"--target", "go"}, flags...)); err != nil {
		t.Fatal(err)
	}
	return cmd
}
