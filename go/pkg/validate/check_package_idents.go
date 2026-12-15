//ff:func feature=tango type=validator control=sequence
//ff:what checkPackageIdents — rejects names whose generated package-level Go identifiers collide or hit reserved ones
package validate

import "github.com/toulminhq/tangocore/go/pkg/ast"

// checkPackageIdents predicts every package-level identifier gen emits
// (cases, Definitions, expression rules, endpoints, Internal runners —
// packageDeclEntries) and rejects any that collides with another one, with a
// Go keyword, with a predeclared identifier generated code uses, with an
// import name or with a generated helper — each would make the generated file
// fail to compile.
func checkPackageIdents(doc *ast.Document) []error {
	entries := append(packageReservedEntries(doc), packageDeclEntries(doc)...)
	return reportIdentCollisions(doc.Path, "", entries)
}
