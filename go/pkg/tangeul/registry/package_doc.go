//ff:type feature=tangdown type=model
//ff:what packageDoc — one document of a TANGDOWN package as the package check read it, with its resolved TANGDOWN-package references
package registry

import "github.com/tangine/tangcore/go/pkg/ast"

// packageDoc is one document of a tangdownPackage: Path is the document path as
// the package check reports it (the package directory as given joined with
// the file name), AST the parsed document, and Tangdown maps each See alias of
// the document whose path names a TANGDOWN package (isTangdownPackageDir) to that
// package. A See alias absent from Tangdown names a Go package.
type packageDoc struct {
	Path  string
	AST   *ast.Document
	Tangdown map[string]*tangdownPackage
}
