//ff:type feature=tango type=model
//ff:what tangoPackage — one checked TANGO package directory with the documents registry read from it
package translatego

import "github.com/toulminhq/tangocore/go/pkg/ast"

// tangoPackage is one directory Translate was given (Dir, as given) with the
// ASTs registry.CheckPackage read from it (Docs, file name order).
type tangoPackage struct {
	Dir  string
	Docs []*ast.Document
}
