//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestParseDoArgKind — a ctx reference, an object, an array and a JSON scalar each parse to their kind
package parser

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestParseDoArgKind covers every case of parseDoArgKind.
func TestParseDoArgKind(t *testing.T) {
	cases := []struct {
		in   string
		kind ast.DoArgKind
	}{
		{`ctx["k"]["s"]`, ast.CtxArg},
		{`{a: 1}`, ast.ObjectArg},
		{`[1, 2]`, ast.ArrayArg},
		{`"s"`, ast.StringArg},
	}
	for _, c := range cases {
		a, _, err := parseDoArgKind(c.in, textAt{line: 1}, "t.md")
		if err != nil || a.Kind != c.kind {
			t.Errorf("parseDoArgKind(%q) = %+v, %v; want kind %v", c.in, a, err, c.kind)
		}
	}
	for _, ref := range []string{`judgments["A"]["results"]`, `ctx["judgments"]["A"]["results"]`} {
		a, rest, err := parseDoArgKind(ref, textAt{line: 1}, "t.md")
		if err != nil || rest != "" || a.Value != "judgments" || a.Sub != "A" || a.Field != "results" {
			t.Fatalf("judgment: %+v, %v", a, err)
		}
	}
}
