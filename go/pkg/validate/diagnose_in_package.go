//ff:func feature=tango type=validator control=sequence pattern=error-collection
//ff:what DiagnoseInPackage — Diagnose for one document of a TANGO package, knowing its package's cases and the kinds of its references
package validate

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// DiagnoseInPackage is Diagnose for doc checked as one document of a TANGO
// package — the package check (registry.DiagnosePackage) calls it per
// document. pkgCases holds the case names of every document of the package,
// so an unqualified case reference (checking, do condition, internal until)
// may name a case of another document of the package (TGV-009). tangoCases
// maps every See alias of doc whose path names a TANGO package to the case
// names of that package — nil for a package that could not be read, whose
// cases are then not checked — and every other See alias is a Go package. With
// it the alias rules a single document cannot decide run too
// (checkAliasKinds): a TANGO-package alias used to call a function or a
// Go-package alias used in checking (TGV-028), and an alias-qualified checking
// target missing from its TANGO package (TGV-009). The errors (TGV) come
// first, then the Lint warnings (TGL), as in Diagnose.
func DiagnoseInPackage(doc *ast.Document, pkgCases map[string]bool, tangoCases map[string]map[string]bool) diag.List {
	errs := append(validationErrs(doc, pkgCases), checkAliasKinds(doc, tangoCases)...)
	return append(toList(errs), lintDiagnostics(doc)...)
}
