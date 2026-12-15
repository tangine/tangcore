//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestDoArgValueKo — a ctx reference, an object, an array and a JSON scalar each parse to their kind
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestDoArgValueKo covers every case of doArgValueKo.
func TestDoArgValueKo(t *testing.T) {
	cases := []struct {
		in   string
		kind ast.DoArgKind
		rest string
	}{
		{`맥락["k"]["s"] x`, ast.CtxArg, " x"},
		{`{a: 1} x`, ast.ObjectArg, " x"},
		{`[1, 2] x`, ast.ArrayArg, " x"},
		{`"s" x`, ast.StringArg, " x"},
	}
	for _, c := range cases {
		a, rest, err := doArgValueKo(c.in, 1, 1, "t.md")
		if err != nil || a.Kind != c.kind || rest != c.rest {
			t.Errorf("doArgValueKo(%q) = %+v, %q, %v; want kind %v rest %q", c.in, a, rest, err, c.kind, c.rest)
		}
	}
	for _, ref := range []string{`판정["A"]["results"]`, `맥락["judgments"]["A"]["results"]`} {
		a, rest, err := doArgValueKo(ref, 1, len(ref), "t.md")
		if err != nil || rest != "" || a.Value != "judgments" || a.Sub != "A" || a.Field != "results" {
			t.Fatalf("judgment: %+v, %v", a, err)
		}
	}
}
