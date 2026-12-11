//ff:func feature=custom type=test control=sequence
//ff:what typeKeys — 목록 없음은 "", 이름 묶음은 이름 수만큼, 이름 없는 항목은 한 번
package custom

import (
	"go/ast"
	"testing"
)

func TestTypeKeys(t *testing.T) {
	f := mustGoFile(t, "p/a.go", "package p\n\nfunc F(a, b int, c string) (bool, error) { panic(0) }\n")
	ft := f.ast.Decls[0].(*ast.FuncDecl).Type
	q := qualifiers{}
	if got := typeKeys(ft.Params, q); got != "int,int,string" {
		t.Errorf("params = %q", got)
	}
	if got := typeKeys(ft.Results, q); got != "bool,error" {
		t.Errorf("results = %q", got)
	}
	if got := typeKeys(nil, q); got != "" {
		t.Errorf("nil = %q", got)
	}
}
