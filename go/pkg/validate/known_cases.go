//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what knownCases — the case names an unqualified case reference may name: the document's own plus its package's
package validate

import "github.com/tangine/tangcore/go/pkg/ast"

// knownCases returns the case names an unqualified case reference of doc may
// name: doc's own cases (caseNameSet) plus pkgCases, the cases of the other
// documents of its package. pkgCases is nil for a single-document check
// (Validate, Diagnose), which treats doc as a one-document package; the
// package check (DiagnoseInPackage) passes every case of the package.
func knownCases(doc *ast.Document, pkgCases map[string]bool) map[string]bool {
	set := caseNameSet(doc)
	for name := range pkgCases {
		set[name] = true
	}
	return set
}
