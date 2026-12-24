//ff:func feature=custom type=test control=sequence
//ff:what goFile.pos — AST 위치가 파일·줄·바이트 열(한글 뒤에서도 바이트)로 바뀐다
package custom

import (
	"go/ast"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestGoFilePos(t *testing.T) {
	f := mustGoFile(t, "p/a.go", "package p\n\nvar 가, X = 1, 2\n")
	x := f.ast.Decls[0].(*ast.GenDecl).Specs[0].(*ast.ValueSpec).Names[1]
	if got := f.pos(x.Pos()); got != (diagnostic.Pos{File: "p/a.go", Line: 3, Col: 10}) {
		t.Errorf("pos = %v", got)
	}
}
