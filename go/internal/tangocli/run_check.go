//ff:func feature=cli type=command control=sequence
//ff:what runCheck — checks one TANGO document file, or every TANGO package under a directory, and reports the diagnostics
package tangocli

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/toulminhq/tangocore/go/internal/check"
	"github.com/toulminhq/tangocore/go/pkg/diag"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// runCheck binds the target workflow to checkDir for a directory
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
	ctx := toulmin.NewContext()
	actions := map[string]any{}
	ctx.Set("actions", actions)
	var diags diag.List
	ctx.Set("directory", info.IsDir())
	actions["tree"] = func() error { diags = checkDir(args[0]); return nil }
	actions["file"] = func() error { diags, err = checkFile(args[0]); return err }
	actions["report"] = func() error { return reportCheck(cmd, diags) }
	return check.InspectTarget(ctx, nil)
}
