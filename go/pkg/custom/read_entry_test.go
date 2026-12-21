//ff:func feature=custom type=test control=iteration dimension=1
//ff:what readEntry — 타입 생략·tangine FuncEntry 타입의 keyed 리터럴은 Fn·Usage로, 리터럴 아님·다른 타입·필드 문제는 까닭
package custom

import (
	"go/ast"
	"testing"
)

func TestReadEntry(t *testing.T) {
	q := qualifiers{tangine: "tm"}
	cases := []struct {
		src, fn, usage string
		bad            bool
	}{
		{"{}", "", "", false},
		{"tm.FuncEntry{Fn: A, Usage: `in: {}`}", "A", "in: {}", false},
		{"{Usage: \"x\", Fn: B}", "B", "x", false},
		{"A", "", "", true},
		{"other.FuncEntry{Fn: A}", "", "", true},
		{"{Fn: A, Usage: u}", "", "", true},
	}
	for _, c := range cases {
		// An elided literal type parses only inside a literal: take it from []T{...}.
		v := mustExpr(t, "[]T{"+c.src+"}").(*ast.CompositeLit).Elts[0]
		raw, why := readEntry(v, q)
		id, _ := raw.fn.(*ast.Ident)
		name := ""
		if id != nil {
			name = id.Name
		}
		if name != c.fn || raw.usage != c.usage || (why != "") != c.bad {
			t.Errorf("%s: %q %q %q", c.src, name, raw.usage, why)
		}
	}
}
