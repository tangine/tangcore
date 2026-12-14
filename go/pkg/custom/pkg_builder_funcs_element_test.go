//ff:func feature=custom type=test control=iteration dimension=1
//ff:what pkgBuilder.funcsElement — 키 없는 원소·문자열 리터럴 아닌 키는 TSV-007과 거짓, 읽을 수 없는 값은 TSV-007로 이름만 기록, 읽히면 entry로
package custom

import (
	"go/ast"
	"reflect"
	"slices"
	"testing"
)

func TestPkgBuilderFuncsElement(t *testing.T) {
	b, f := builderOf(t, "var Funcs = tm.Registry{A, name: {}, \"B\": B, \"Do\": {Fn: Do}}\n\nfunc Do(c tm.Context, s tm.Backing) error { c.Set(\"k\", 1); return nil }\n")
	var got []bool
	for _, el := range b.funcs.value.(*ast.CompositeLit).Elts {
		got = append(got, b.funcsElement(f, el))
	}
	if !slices.Equal(got, []bool{false, false, true, true}) {
		t.Errorf("known = %v", got)
	}
	want := []string{"p/a.go:5:25 " + CodeFuncsLiteral, "p/a.go:5:28 " + CodeFuncsLiteral, "p/a.go:5:38 " + CodeFuncsLiteral}
	if codes := diagCodes("", b.diags); !slices.Equal(codes, want) {
		t.Errorf("diags = %v", codes)
	}
	if len(b.pkg.Funcs) != 2 || !reflect.DeepEqual(b.pkg.Funcs[0], Func{Name: "B", Pos: f.pos(b.funcs.value.(*ast.CompositeLit).Elts[2].(*ast.KeyValueExpr).Key.Pos())}) || b.pkg.Funcs[1].Kind != KindDo {
		t.Errorf("funcs = %+v", b.pkg.Funcs)
	}
}
