//ff:func feature=tangdown type=validator control=iteration dimension=2 pattern=error-collection
//ff:what checkFuncs — every document's alias-qualified calls checked against the Funcs of their Go packages
package translatego

import (
	"errors"

	"github.com/tangine/tangcore/go/pkg/gen"
)

// checkFuncs runs gen.CheckFuncs on every document of pkgs and joins what
// they find (errors.Join, document order), so all of them are reported at
// once rather than the first one generation stops at. nil means none.
func checkFuncs(pkgs []tangdownPackage) error {
	var errs []error
	for _, p := range pkgs {
		for _, d := range p.Docs {
			errs = append(errs, gen.CheckFuncs(d))
		}
	}
	return errors.Join(errs...)
}
