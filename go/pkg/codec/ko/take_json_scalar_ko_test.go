//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestTakeJSONScalarKo — encoding/json decodes each JSON scalar kind; malformed literals and non-scalars are errors
package ko

import (
	"reflect"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestTakeJSONScalarKo checks that takeJSONScalarKo decodes a string (standard
// escapes), a number (text kept), true/false and null at the start of the text
// and returns the rest, and that a malformed literal or an object/array start
// is an error.
func TestTakeJSONScalarKo(t *testing.T) {
	ok := []struct {
		in   string
		want ast.DoArg
		rest string
	}{
		{`"a\"bé\n", x`, ast.DoArg{Kind: ast.StringArg, Value: "a\"bé\n"}, ", x"},
		{`-1.5e3}`, ast.DoArg{Kind: ast.NumberArg, Value: "-1.5e3"}, "}"},
		{`0 ]`, ast.DoArg{Kind: ast.NumberArg, Value: "0"}, " ]"},
		{`true}`, ast.DoArg{Kind: ast.BoolArg, Value: "true"}, "}"},
		{`false,`, ast.DoArg{Kind: ast.BoolArg, Value: "false"}, ","},
		{`null]`, ast.DoArg{Kind: ast.NullArg}, "]"},
	}
	for _, c := range ok {
		got, rest, err := takeJSONScalarKo(c.in, 1, "t.md")
		if err != nil || !reflect.DeepEqual(got, c.want) || rest != c.rest {
			t.Errorf("%q = %+v, %q, %v", c.in, got, rest, err)
		}
	}
	for _, in := range []string{`tru}`, `-}`, `"open`, `x`, `{`, `[`, ``} {
		if _, _, err := takeJSONScalarKo(in, 1, "t.md"); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}
