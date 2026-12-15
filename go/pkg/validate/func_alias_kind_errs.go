//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what funcAliasKindErrs — rejects a function called through an alias that names a TANGO package (TGV-028)
package validate

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// funcAliasKindErrs reports every function call of doc (funcAliasSites)
// whose alias names a TANGO package (a key of tangoCases): a TANGO package
// offers cases to judge, not functions, so only a Go-package alias can be
// called (TGV-028).
func funcAliasKindErrs(doc *ast.Document, tangoCases map[string]map[string]bool) []error {
	var errs []error
	for _, s := range funcAliasSites(doc) {
		if _, isTango := tangoCases[s.Alias]; isTango {
			errs = append(errs, errAt(doc.Path, s.At, diag.CodeRefKind, "%s calls a function through %q, which names a TANGO package, not a Go package", s.Owner, s.Alias))
		}
	}
	return errs
}
