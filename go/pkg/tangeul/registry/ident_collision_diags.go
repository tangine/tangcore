//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what identCollisionDiags — names of different documents of one package that become the same package-level Go identifier (TGV-025)
package registry

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangcore/go/pkg/validate"
)

// identCollisionDiags reports, over the documents of p in file name order,
// every name of one document that becomes the same package-level Go
// identifier as a declaration or import name of another
// (validate.PackageIdentCollisions, TGV-025): gen generates the documents of
// a package into one Go package (gen.GeneratePackage).
func identCollisionDiags(p *tangdownPackage) diag.List {
	docs := make([]*ast.Document, len(p.Docs))
	for i, d := range p.Docs {
		docs[i] = d.AST
	}
	return validate.PackageIdentCollisions(docs)
}
