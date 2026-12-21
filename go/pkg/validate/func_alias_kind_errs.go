//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what funcAliasKindErrs — rejects a function called through an alias that names a TANGDOWN package (TGV-028)
package validate

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

// funcAliasKindErrs reports every function call of doc (funcAliasSites)
// whose alias names a TANGDOWN package (a key of tangdownCases): a TANGDOWN package
// offers cases to judge, not functions, so only a Go-package alias can be
// called (TGV-028).
func funcAliasKindErrs(doc *ast.Document, tangdownCases map[string]map[string]bool) []error {
	var errs []error
	for _, s := range funcAliasSites(doc) {
		if _, isTangdown := tangdownCases[s.Alias]; isTangdown {
			errs = append(errs, errAt(doc.Path, s.At, diag.CodeRefKind, "%s calls a function through %q, which names a TANGDOWN package, not a Go package", s.Owner, s.Alias))
		}
	}
	return errs
}
