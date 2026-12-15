//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestRenderJSONScalarKo — scalar arguments render as standard JSON text; values with no JSON form are refused
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestRenderJSONScalarKo checks that renderJSONScalarKo writes a string with JSON
// escapes (HTML characters kept), a number as its JSON text, true/false and
// null, and refuses a number that is not JSON number text, a bool or null with
// a stray value, and a non-scalar kind.
func TestRenderJSONScalarKo(t *testing.T) {
	ok := []struct {
		a    ast.DoArg
		want string
	}{
		{ast.DoArg{Kind: ast.StringArg, Value: "a\"b\n<&>"}, `"a\"b\n<&>"`},
		{ast.DoArg{Kind: ast.StringArg}, `""`},
		{ast.DoArg{Kind: ast.NumberArg, Value: "-1.5e3"}, "-1.5e3"},
		{ast.DoArg{Kind: ast.BoolArg, Value: "false"}, "false"},
		{ast.DoArg{Kind: ast.NullArg}, "null"},
	}
	for _, c := range ok {
		if got, good := renderJSONScalarKo(c.a); !good || got != c.want {
			t.Errorf("%+v = %q, %v; want %q", c.a, got, good, c.want)
		}
	}
	for _, a := range []ast.DoArg{
		{Kind: ast.NumberArg}, {Kind: ast.NumberArg, Value: "007"}, {Kind: ast.NumberArg, Value: "1 "},
		{Kind: ast.BoolArg, Value: "True"}, {Kind: ast.NullArg, Value: "nil"}, {Kind: ast.CtxArg, Value: "k"},
	} {
		if _, good := renderJSONScalarKo(a); good {
			t.Errorf("%+v: expected refusal", a)
		}
	}
}
