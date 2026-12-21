//ff:func feature=tangdown type=codegen control=sequence
//ff:what GenerateWithOptions — emit the document as one self-contained formatted Go file (a one-document package)
package gen

import "github.com/tangine/tangcore/go/pkg/ast"

// GenerateWithOptions generates the Go file of doc as a one-document package:
// the file carries the shared tangdown* helpers it needs itself
// (generateDocument with inline helpers). The documents of a package of more
// than one document are generated together with GeneratePackage, which writes
// the helpers once.
func GenerateWithOptions(doc *ast.Document, opts GenerateOptions) (string, error) {
	if err := checkCaseBindings([]*ast.Document{doc}); err != nil {
		return "", err
	}
	return generateDocument(doc, opts, true)
}
