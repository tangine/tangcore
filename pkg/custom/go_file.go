//ff:type feature=custom type=model
//ff:what goFile — 파싱한 .go 파일 하나(경로·원문·AST·FileSet)
package custom

import (
	"go/ast"
	"go/token"
)

// goFile is one .go file that parsed: its path, its source (for the
// source text of type expressions), its AST and the FileSet its
// positions belong to.
type goFile struct {
	path string
	src  []byte
	ast  *ast.File
	fset *token.FileSet
}
