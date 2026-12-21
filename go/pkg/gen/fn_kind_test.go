//ff:func feature=tangdown type=analyzer control=sequence
//ff:what TestFnKind — top-level function, method of the same name, variable, and selector Fn values
package gen

import (
	goast "go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestFnKind(t *testing.T) {
	src := "package p\n\nvar V = F\n\nfunc (T) F() {}\n\nfunc F(Context, Backing) error { return nil }\n"
	f, err := parser.ParseFile(token.NewFileSet(), "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	files := []*goast.File{f}
	if got := fnKind(goast.NewIdent("F"), files); got != funcKindDo {
		t.Errorf("F: got %v, want do", got)
	}
	if got := fnKind(goast.NewIdent("V"), files); got != funcKindUnknown {
		t.Errorf("V: got %v, want unknown", got)
	}
	sel := &goast.SelectorExpr{X: goast.NewIdent("x"), Sel: goast.NewIdent("F")}
	if got := fnKind(sel, files); got != funcKindUnknown {
		t.Errorf("x.F: got %v, want unknown", got)
	}
}
