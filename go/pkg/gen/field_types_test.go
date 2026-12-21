//ff:func feature=tangdown type=analyzer control=sequence
//ff:what TestFieldTypes — nil list, unnamed fields count once, a, b T counts twice
package gen

import (
	goast "go/ast"
	"go/parser"
	"testing"
)

func TestFieldTypes(t *testing.T) {
	if got := fieldTypes(nil); got != nil {
		t.Errorf("nil: got %v", got)
	}
	e, err := parser.ParseExpr("func(a, b int, c string) (int, error)")
	if err != nil {
		t.Fatal(err)
	}
	ft := e.(*goast.FuncType)
	params := fieldTypes(ft.Params)
	pl := ft.Params.List
	if len(params) != 3 || params[0] != pl[0].Type || params[1] != pl[0].Type || params[2] != pl[1].Type {
		t.Errorf("params: got %v", params)
	}
	results := fieldTypes(ft.Results)
	rl := ft.Results.List
	if len(results) != 2 || results[0] != rl[0].Type || results[1] != rl[1].Type {
		t.Errorf("results: got %v", results)
	}
}
