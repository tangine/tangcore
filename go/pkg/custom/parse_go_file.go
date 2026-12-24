//ff:func feature=custom type=parser control=sequence
//ff:what parseGoFile — go/parser로 파일 하나를 모든 오류까지 파싱한다. 문법 오류가 있으면 AST 없이 오류마다 TSP-002
package custom

import (
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// parseGoFile parses src (the file path) with go/parser, reporting all
// errors, not only the first ten. A file with syntax errors returns no
// AST: its partial tree would give false findings. With the source
// passed as bytes, go/parser reports syntax errors only, always as a
// scanner.ErrorList (its documented contract), so the assertion holds.
func parseGoFile(fset *token.FileSet, path string, src []byte) (*ast.File, []diagnostic.Diagnostic) {
	f, err := parser.ParseFile(fset, path, src, parser.AllErrors|parser.SkipObjectResolution)
	if err != nil {
		return nil, syntaxDiags(err.(scanner.ErrorList))
	}
	return f, nil
}
