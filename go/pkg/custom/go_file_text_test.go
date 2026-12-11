//ff:func feature=custom type=test control=sequence
//ff:what goFile.text — 노드의 원문을 쓴 그대로(공백·주석 포함) 돌려준다
package custom

import (
	"go/ast"
	"testing"
)

func TestGoFileText(t *testing.T) {
	f := mustGoFile(t, "p/a.go", "package p\n\nvar v map[string] /* c */ []int\n")
	typ := f.ast.Decls[0].(*ast.GenDecl).Specs[0].(*ast.ValueSpec).Type
	if got := f.text(typ); got != "map[string] /* c */ []int" {
		t.Errorf("text = %q", got)
	}
}
