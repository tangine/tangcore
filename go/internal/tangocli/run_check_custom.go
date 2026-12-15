//ff:func feature=cli type=command control=iteration dimension=1
//ff:what runCheckCustom — checks the Go host functions under PATH (default .) with pkg/custom and prints the sorted diagnostics and a count
package tangocli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/toulminhq/tangocore/go/internal/check"
	"github.com/toulminhq/tangocore/go/pkg/custom"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// runCheckCustom checks the folder args[0] ("." without arguments) with
// custom.ParseDir. A path that does not exist or is not a folder is returned
// as an error at once. The diagnostics go to stdout sorted (custom.Sort),
// one String() line each, then "check N, lint M"; any check-level
// diagnostic makes the exit status 1 (customCounts).
func runCheckCustom(cmd *cobra.Command, args []string) error {
	path := "."
	if len(args) == 1 {
		path = args[0]
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s: not a folder", path)
	}
	ctx := toulmin.NewContext()
	actions := map[string]any{}
	ctx.Set("actions", actions)
	var diags []custom.Diagnostic
	actions["parse"] = func() error { _, diags = custom.ParseDir(path); return nil }
	actions["report"] = func() error {
		custom.Sort(diags)
		out := cmd.OutOrStdout()
		for _, d := range diags {
			fmt.Fprintln(out, d.String())
		}
		checks, lints := customCounts(diags)
		ctx.Set("checks", checks)
		fmt.Fprintf(out, "check %d, lint %d\n", checks, lints)
		return nil
	}
	actions["fail"] = func() error {
		checks, _ := customCounts(diags)
		return fmt.Errorf("%s: %d check diagnostics", path, checks)
	}
	return check.InspectCustom(ctx, nil)
}
