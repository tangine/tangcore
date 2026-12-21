//ff:func feature=tangdown type=analyzer control=sequence
//ff:what TestIsIdent — matching identifier, other identifier, non-identifier expression
package gen

import (
	goast "go/ast"
	"testing"
)

func TestIsIdent(t *testing.T) {
	if !isIdent(goast.NewIdent("x"), "x") {
		t.Error("x: got false, want true")
	}
	if isIdent(goast.NewIdent("y"), "x") {
		t.Error("y: got true, want false")
	}
	sel := &goast.SelectorExpr{X: goast.NewIdent("p"), Sel: goast.NewIdent("x")}
	if isIdent(sel, "x") {
		t.Error("p.x: got true, want false")
	}
}
