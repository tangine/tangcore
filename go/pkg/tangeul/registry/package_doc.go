//ff:type feature=tango type=model
//ff:what packageDoc — one document of a TANGO package as the package check read it, with its resolved TANGO-package references
package registry

import "github.com/toulminhq/tangocore/go/pkg/ast"

// packageDoc is one document of a tangoPackage: Path is the document path as
// the package check reports it (the package directory as given joined with
// the file name), AST the parsed document, and Tango maps each See alias of
// the document whose path names a TANGO package (isTangoPackageDir) to that
// package. A See alias absent from Tango names a Go package.
type packageDoc struct {
	Path  string
	AST   *ast.Document
	Tango map[string]*tangoPackage
}
