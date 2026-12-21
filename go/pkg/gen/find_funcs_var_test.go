//ff:func feature=tangdown type=analyzer control=iteration dimension=1
//ff:what TestFindFuncsVar — no Funcs, Funcs with and without initializer, found in a later file
package gen

import (
	goast "go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestFindFuncsVar(t *testing.T) {
	srcs := []string{
		"package p\n",
		"package p\n\nfunc F() {}\n\nvar X = 1\n",
		"package p\n\nvar Funcs int\n",
		"package p\n\nvar Funcs = 7\n",
	}
	fset := token.NewFileSet()
	var files []*goast.File
	for _, src := range srcs {
		f, err := parser.ParseFile(fset, "p.go", src, 0)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	if v, ok := findFuncsVar(files[:2]); ok || v != nil {
		t.Errorf("no Funcs: got %v, %v", v, ok)
	}
	if v, ok := findFuncsVar(files[:3]); !ok || v != nil {
		t.Errorf("Funcs without value: got %v, %v", v, ok)
	}
	v, ok := findFuncsVar([]*goast.File{files[1], files[3]})
	if lit, isLit := v.(*goast.BasicLit); !ok || !isLit || lit.Value != "7" {
		t.Errorf("Funcs = 7: got %v, %v", v, ok)
	}
	if v, ok := findFuncsVar(nil); ok || v != nil {
		t.Errorf("no files: got %v, %v", v, ok)
	}
}
