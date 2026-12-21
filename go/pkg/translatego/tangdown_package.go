//ff:type feature=tangdown type=model
//ff:what tangdownPackage — one checked TANGDOWN package directory with the documents registry read from it
package translatego

import "github.com/tangine/tangcore/go/pkg/ast"

// tangdownPackage is one directory Translate was given (Dir, as given) with the
// ASTs registry.CheckPackage read from it (Docs, file name order).
type tangdownPackage struct {
	Dir  string
	Docs []*ast.Document
}
