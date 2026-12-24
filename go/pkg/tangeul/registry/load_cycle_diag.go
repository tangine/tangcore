//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what loadCycleDiag — the TGV-032 of a package load cycle, at the See that closes it
package registry

import (
	"strconv"
	"strings"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// loadCycleDiag reports the package load cycle closed by See s of document d:
// chain is the active reference path from the package s refers back to up to
// d's package, so the cycle reads chain..., chain[0]. Generated Go packages
// cannot import each other in a cycle, so the cycle is an error (TGV-032).
func loadCycleDiag(chain []*tangdownPackage, d *packageDoc, s ast.See) diagnostic.Diagnostic {
	parts := make([]string, 0, len(chain)+1)
	for _, p := range chain {
		parts = append(parts, strconv.Quote(p.Dir))
	}
	parts = append(parts, strconv.Quote(chain[0].Dir))
	return located(diag.Errorf(diag.CodePackageLoad, d.Path, 0, "see %q: TANGDOWN package load cycle: %s", s.Alias, strings.Join(parts, " -> ")), s.PackageSpan, seeAt(s))
}
