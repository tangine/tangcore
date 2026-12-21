//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what PackageIdentCollisions — TGV-025 for names of different documents of one package that become the same package-level Go identifier
package validate

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

// PackageIdentCollisions checks the documents of one TANGDOWN package, which gen
// generates into one Go package (gen.GeneratePackage), for names of different
// documents that become the same package-level Go identifier — a
// declaration of one document (a case's new<Case>Graph, <case>Graph and
// Checking<Case>, a Definition, an expression rule, an endpoint, an Internal
// runner) equal to a declaration or an import name of another (TGV-025). Each
// collision is reported once, at the later document's entry, in document
// order. Collisions inside one document are Diagnose's (TGV-025), and the same
// name of the same kind declared by two documents is the package check's
// TGV-030; neither is reported again here. registry.DiagnosePackage calls it
// with the documents of the package directory.
func PackageIdentCollisions(docs []*ast.Document) diag.List {
	x := newPackageIdentIndex()
	var errs []error
	for _, d := range docs {
		errs = append(errs, x.addDoc(d)...)
	}
	return toList(errs)
}
