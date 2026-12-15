//ff:func feature=tango type=validator control=sequence
//ff:what checkReservedFileName — TGV-038: the Go file generated from the document would get a reserved name
package validate

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// checkReservedFileName reports TGV-038 when the Go file generated from doc
// (goFileName of doc.Path) has a reserved name (reservedFileProblem). A
// document without a path (a hand-built AST) generates no file of its own
// name and is not checked.
func checkReservedFileName(doc *ast.Document) []error {
	if doc.Path == "" {
		return nil
	}
	file := goFileName(doc.Path)
	if why := reservedFileProblem(file); why != "" {
		return []error{errAt(doc.Path, doc.SubjectSpan, diag.CodeReservedFileName, "document file generates Go file %q, which %s; rename the document file", file, why)}
	}
	return nil
}
