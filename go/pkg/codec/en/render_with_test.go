//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestRenderWith — renderWith covers the empty, single-term, multi-term, terms+block, block-only, and argument-error forms
package en

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestRenderWith checks the empty clause, the single-term ("with" only) and
// multi-term ("with" then "and"...) forms, the {…} block placed after the
// terms or alone, and that an unrenderable argument is an error.
func TestRenderWith(t *testing.T) {
	args := []ast.DoArg{{Name: "n", Kind: ast.NumberArg, Value: "1"}}
	cases := []struct {
		with []string
		args []ast.DoArg
		want string
	}{
		{nil, nil, ""},
		{[]string{"a"}, nil, " with `a`"},
		{[]string{"a", "b", "c"}, nil, " with `a` and `b` and `c`"},
		{[]string{"a", "b"}, args, " with `a` and `b` and {n: 1}"},
		{nil, args, " with {n: 1}"},
	}
	for _, c := range cases {
		if got, err := renderWith(c.with, c.args); err != nil || got != c.want {
			t.Errorf("renderWith(%v, %+v) = %q, %v, want %q", c.with, c.args, got, err, c.want)
		}
	}
	if _, err := renderWith([]string{"a"}, []ast.DoArg{{Name: "n", Kind: "bool"}}); err == nil {
		t.Error("unrenderable argument: expected error")
	}
}
