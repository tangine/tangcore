//ff:func feature=custom type=test control=iteration dimension=1
//ff:what rawEntry.field — Fn은 식, Usage는 문자열 리터럴 값을 두고, 리터럴 아닌 Usage·키 없는 원소·모르는 필드는 까닭
package custom

import (
	"go/ast"
	"strings"
	"testing"
)

func TestRawEntryField(t *testing.T) {
	elts := mustExpr(t, "T{Fn: Charge, Usage: \"in: {}\", Usage: u, Charge, Name: \"x\"}").(*ast.CompositeLit).Elts
	var r rawEntry
	want := []string{"", "", "not a string literal", "not a keyed", "unknown field Name"}
	for i, el := range elts {
		if why := r.field(el); (why == "") != (want[i] == "") || !strings.Contains(why, want[i]) {
			t.Errorf("element %d: %q, want %q", i, why, want[i])
		}
	}
	if id, _ := r.fn.(*ast.Ident); id == nil || id.Name != "Charge" || r.usage != "in: {}" {
		t.Errorf("r = %+v", r)
	}
}
