//ff:func feature=cli type=command control=selection
//ff:what reportError — prints a command error once and maps it to the process exit code
package tangocli

import (
	"errors"
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

// reportError writes err to w exactly once and returns the exit code: nil is
// 0; a usageError prints "Error: <msg>" followed by the failing command's
// usage block and is 2; anything else (an invalid or unparsable input document,
// or an I/O failure) prints the bare message — already in `file:line: …` form
// for document diagnostics — and is 1.
func reportError(w io.Writer, cmd *cobra.Command, err error) int {
	var ue *usageError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &ue):
		fmt.Fprintf(w, "Error: %v\n", err)
		if cmd != nil {
			fmt.Fprint(w, cmd.UsageString())
		}
		return 2
	default:
		fmt.Fprintln(w, err)
		return 1
	}
}
