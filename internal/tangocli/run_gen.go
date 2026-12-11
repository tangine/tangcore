//ff:func feature=cli type=command control=sequence
//ff:what runGen — tango gen: checks the input like tango check md and, with no error, generates it for the --target
package tangocli

import (
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

// runGen generates args[0] — a directory, a .md or a .geul — for the required
// --target (genTarget; only "go"). The input is first checked the way `tango
// check` checks it, the Funcs check included (genDiags); any error
// diagnostic stops it with the same lines check prints, and nothing is
// generated (warnings go to stderr and generation goes on). A directory or a
// .md is then translated package by package with translatego (genPackages) into
// the -o folder; a .geul takes the former single-document gen path with the
// document the check read (genGeul).
func runGen(cmd *cobra.Command, args []string) error {
	if _, err := genTarget(cmd); err != nil {
		return err
	}
	out, err := cmd.Flags().GetString("out")
	if err != nil {
		return err
	}
	info, err := os.Stat(args[0])
	if err != nil {
		return err
	}
	doc, diags, err := genDiags(args[0], info.IsDir())
	if err != nil {
		return err
	}
	if err := gateDiags(cmd, diags); err != nil {
		return err
	}
	if info.IsDir() || filepath.Ext(args[0]) == ".md" {
		return genPackages(args[0], info.IsDir(), out)
	}
	return genGeul(cmd, doc, args[0], out)
}
