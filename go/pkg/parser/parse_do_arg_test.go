//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestParseDoArg — ctx, string, and number arguments, and the name/colon/value errors
package parser

import (
	"reflect"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestParseDoArg checks that parseDoArg reads `name: value` with each value
// kind and rejects a missing or digit-led name, a missing ':', unsupported
// literals, an unterminated string, and a decimal point.
func TestParseDoArg(t *testing.T) {
	ok := []struct {
		in   string
		want ast.DoArg
		rest string
	}{
		{"list: ctx[\"list\"], x", ast.DoArg{Name: "list", Kind: ast.CtxArg, Value: "list"}, ", x"},
		{" 열쇠 :\"money\"}", ast.DoArg{Name: "열쇠", Kind: ast.StringArg, Value: "money"}, "}"},
		{"n_2: 42 }", ast.DoArg{Name: "n_2", Kind: ast.NumberArg, Value: "42"}, " }"},
		{"a: true}", ast.DoArg{Name: "a", Kind: ast.BoolArg, Value: "true"}, "}"},
		{"a: null}", ast.DoArg{Name: "a", Kind: ast.NullArg}, "}"},
		{"a: -1}", ast.DoArg{Name: "a", Kind: ast.NumberArg, Value: "-1"}, "}"},
		{"a: 1.5}", ast.DoArg{Name: "a", Kind: ast.NumberArg, Value: "1.5"}, "}"},
	}
	for _, c := range ok {
		got, rest, err := parseDoArg(c.in, textAt{line: 1}, "t.md")
		if err != nil || !reflect.DeepEqual(got, c.want) || rest != c.rest {
			t.Errorf("%q = %+v, %q, %v", c.in, got, rest, err)
		}
	}
	for _, in := range []string{": 1", "2a: 1", "a 1", "a: tru", "a: -", "a: money", "a: \"money"} {
		if _, _, err := parseDoArg(in, textAt{line: 1}, "t.md"); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}
