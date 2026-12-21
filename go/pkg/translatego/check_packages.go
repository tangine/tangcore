//ff:func feature=tangdown type=validator control=iteration dimension=1 pattern=error-collection
//ff:what checkPackages — the package check of every directory: the documents read and all the diagnostics
package translatego

import (
	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangcore/go/pkg/tangeul/registry"
)

// checkPackages runs registry.CheckPackage on every directory of dirs, in
// order, and returns one tangdownPackage per directory (no documents for one
// that cannot be read) and the diagnostics of all of them.
func checkPackages(dirs []string) ([]tangdownPackage, diag.List) {
	pkgs := make([]tangdownPackage, 0, len(dirs))
	var diags diag.List
	for _, dir := range dirs {
		docs, ds := registry.CheckPackage(dir)
		pkgs = append(pkgs, tangdownPackage{Dir: dir, Docs: docs})
		diags = append(diags, ds...)
	}
	return pkgs, diags
}
