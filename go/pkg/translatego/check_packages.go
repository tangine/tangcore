//ff:func feature=tango type=validator control=iteration dimension=1 pattern=error-collection
//ff:what checkPackages — the package check of every directory: the documents read and all the diagnostics
package translatego

import (
	"github.com/toulminhq/tangocore/go/pkg/diag"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/registry"
)

// checkPackages runs registry.CheckPackage on every directory of dirs, in
// order, and returns one tangoPackage per directory (no documents for one
// that cannot be read) and the diagnostics of all of them.
func checkPackages(dirs []string) ([]tangoPackage, diag.List) {
	pkgs := make([]tangoPackage, 0, len(dirs))
	var diags diag.List
	for _, dir := range dirs {
		docs, ds := registry.CheckPackage(dir)
		pkgs = append(pkgs, tangoPackage{Dir: dir, Docs: docs})
		diags = append(diags, ds...)
	}
	return pkgs, diags
}
