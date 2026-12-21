//ff:func feature=tangdown type=validator control=sequence pattern=error-collection
//ff:what DiagnoseInPackage — Diagnose for one document of a TANGDOWN package, knowing its package's cases and the kinds of its references
package validate

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

// DiagnoseInPackage is Diagnose for doc checked as one document of a TANGDOWN
// package — the package check (registry.DiagnosePackage) calls it per
// document. pkgCases holds the case names of every document of the package,
// so an unqualified case reference (checking, do condition, internal until)
// may name a case of another document of the package (TGV-009). tangdownCases
// maps every See alias of doc whose path names a TANGDOWN package to the case
// names of that package — nil for a package that could not be read, whose
// cases are then not checked — and every other See alias is a Go package. With
// it the alias rules a single document cannot decide run too
// (checkAliasKinds): a TANGDOWN-package alias used to call a function or a
// Go-package alias used in checking (TGV-028), and an alias-qualified checking
// target missing from its TANGDOWN package (TGV-009). The errors (TGV) come
// first, then the Lint warnings (TGL), as in Diagnose.
func DiagnoseInPackage(doc *ast.Document, pkgCases map[string]bool, tangdownCases map[string]map[string]bool) diag.List {
	errs := append(validationErrs(doc, pkgCases), checkAliasKinds(doc, tangdownCases)...)
	return append(toList(errs), lintDiagnostics(doc)...)
}
