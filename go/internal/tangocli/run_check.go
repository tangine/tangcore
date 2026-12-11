//ff:func feature=cli type=command control=sequence
//ff:what runCheck — checks one TANGO document file, or every TANGO package under a directory, and reports the diagnostics
package tangocli

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/toulminhq/tango/go/pkg/diag"
)

// runCheck checks args[0] (if-else, one level): a directory with checkDir
// (every TANGO package under it, the package check), anything else with
// checkFile (that one document, the single-document rules). A path that does
// not exist, or a file that is neither .md nor .geul, is returned as an error
// at once. The diagnostics (the Funcs check's among them) are reported by reportCheck,
// which prints "ok" or returns the error that makes the exit status 1.
func runCheck(cmd *cobra.Command, args []string) error {
	info, err := os.Stat(args[0])
	if err != nil {
		return err
	}
	var diags diag.List
	if info.IsDir() {
		diags = checkDir(args[0])
	} else if diags, err = checkFile(args[0]); err != nil {
		return err
	}
	return reportCheck(cmd, diags)
}
