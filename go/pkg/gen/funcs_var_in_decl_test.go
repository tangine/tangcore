//ff:func feature=tangdown type=analyzer control=iteration dimension=1
//ff:what TestFuncsVarInDecl — Funcs with and without an initializer, other vars, consts and funcs
package gen

import (
	"go/parser"
	"go/token"
	"testing"
)

func TestFuncsVarInDecl(t *testing.T) {
	src := "package p\n\nconst Funcs = 1\n\nfunc f() {}\n\nvar x = 1\n\nvar (\n\ty = 2\n\ta, Funcs int\n)\n\nvar b, Funcs = 1, 2\n"
	f, err := parser.ParseFile(token.NewFileSet(), "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	type result struct {
		hasValue bool
		found    bool
	}
	want := []result{{false, false}, {false, false}, {false, false}, {false, true}, {true, true}}
	for i, d := range f.Decls {
		value, found := funcsVarInDecl(d)
		if got := (result{value != nil, found}); got != want[i] {
			t.Errorf("decl %d: got %+v, want %+v", i, got, want[i])
		}
	}
}
