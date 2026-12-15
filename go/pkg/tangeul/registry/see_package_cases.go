//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what seePackageCases — the case names of each TANGO package a document refers to, TGV-032 for one that cannot be read
package registry

import (
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// seePackageCases returns, for every See of d whose path names a TANGO
// package, the alias mapped to that package's case names (packageCases) — the
// tangoCases validate.DiagnoseInPackage takes — and a TGV-032 at the See for a
// package that cannot be read (packageReadErr), whose alias then maps to nil
// so its cases are not checked. The map is never nil: an empty one still means
// "package check" to validate.
func seePackageCases(d *packageDoc) (map[string]map[string]bool, diag.List) {
	cases := make(map[string]map[string]bool)
	var out diag.List
	for _, s := range d.AST.Sees {
		p, ok := d.Tango[s.Alias]
		if !ok {
			continue
		}
		if err := packageReadErr(p); err != nil {
			out = append(out, located(diag.Errorf(diag.CodePackageLoad, d.Path, 0, "see %q: cannot read TANGO package %q: %v", s.Alias, p.Dir, err), s.PackageSpan, seeAt(s)))
			cases[s.Alias] = nil
			continue
		}
		cases[s.Alias] = packageCases(p)
	}
	return cases, out
}
