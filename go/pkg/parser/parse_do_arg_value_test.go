//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestParseDoArgValue — ctx refs, strings, objects, arrays and numbers parse; bad values and unterminated strings fail
package parser

import (
	"reflect"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestParseDoArgValue covers every branch of parseDoArgValue.
func TestParseDoArgValue(t *testing.T) {
	ok := []struct {
		in   string
		want ast.DoArg
		rest string
	}{
		{` ctx["a"]["b"] }`, ast.DoArg{Kind: ast.CtxArg, Value: "a", Sub: "b"}, " }"},
		{`"money", x`, ast.DoArg{Kind: ast.StringArg, Value: "money"}, ", x"},
		{`{n: 1}}`, ast.DoArg{Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "n", Kind: ast.NumberArg, Value: "1"}}}, "}"},
		{`[1, "a"]}`, ast.DoArg{Kind: ast.ArrayArg, Items: []ast.DoArg{{Kind: ast.NumberArg, Value: "1"}, {Kind: ast.StringArg, Value: "a"}}}, "}"},
		{`403}`, ast.DoArg{Kind: ast.NumberArg, Value: "403"}, "}"},
		{`-1.5e3}`, ast.DoArg{Kind: ast.NumberArg, Value: "-1.5e3"}, "}"},
		{`false]`, ast.DoArg{Kind: ast.BoolArg, Value: "false"}, "]"},
		{`null, x`, ast.DoArg{Kind: ast.NullArg}, ", x"},
		{`"a\"b\u0041\n"}`, ast.DoArg{Kind: ast.StringArg, Value: "a\"bA\n"}, "}"},
	}
	for _, c := range ok {
		got, rest, err := parseDoArgValue(c.in, textAt{line: 1}, "t.md")
		if err != nil || !reflect.DeepEqual(got, c.want) || rest != c.rest {
			t.Errorf("%q = %+v, %q, %v", c.in, got, rest, err)
		}
	}
	for _, in := range []string{`"open`, `x`, `1.`, `-`, `tru`} {
		if _, _, err := parseDoArgValue(in, textAt{line: 1}, "t.md"); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}
