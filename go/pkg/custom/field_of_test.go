//ff:func feature=custom type=test control=sequence
//ff:what fieldOf — 이름: 값 원소는 이름과 값, 키 없는 원소·식별자 아닌 키는 "", nil
package custom

import (
	"go/ast"
	"testing"
)

func TestFieldOf(t *testing.T) {
	elts := mustExpr(t, "T{Fn: A, B, \"k\": C}").(*ast.CompositeLit).Elts
	if name, v := fieldOf(elts[0]); name != "Fn" || v.(*ast.Ident).Name != "A" {
		t.Errorf("keyed: %q %v", name, v)
	}
	if name, v := fieldOf(elts[1]); name != "" || v != nil {
		t.Errorf("positional: %q %v", name, v)
	}
	if name, v := fieldOf(elts[2]); name != "" || v != nil {
		t.Errorf("string key: %q %v", name, v)
	}
}
