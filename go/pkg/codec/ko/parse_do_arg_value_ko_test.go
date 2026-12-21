//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestParseDoArgValueKo — the value kinds (incl. a two-level 맥락 reference, nested objects/arrays) and the string/decimal/depth/nesting errors
package ko

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestParseDoArgValueKo checks each value kind — a number, an empty string, a
// one- and a two-level ctx reference, an object, an array, nested empty {} and
// [] — and the error paths: an unterminated string, a decimal point, a
// three-level path, and a malformed nested object or array.
func TestParseDoArgValueKo(t *testing.T) {
	ok := []struct {
		in   string
		want ast.DoArg
		rest string
	}{
		{" 7, b", ast.DoArg{Kind: ast.NumberArg, Value: "7"}, ", b"},
		{"\"\"", ast.DoArg{Kind: ast.StringArg, Value: ""}, ""},
		{"3.14}", ast.DoArg{Kind: ast.NumberArg, Value: "3.14"}, "}"},
		{"-1.5e3]", ast.DoArg{Kind: ast.NumberArg, Value: "-1.5e3"}, "]"},
		{"false, x", ast.DoArg{Kind: ast.BoolArg, Value: "false"}, ", x"},
		{"null}", ast.DoArg{Kind: ast.NullArg}, "}"},
		{"\"a\\\"b\\u0041\"}", ast.DoArg{Kind: ast.StringArg, Value: "a\"bA"}, "}"},
		{"맥락[\"k\"]}", ast.DoArg{Kind: ast.CtxArg, Value: "k"}, "}"},
		{"맥락[\"user\"][\"id\"]}", ast.DoArg{Kind: ast.CtxArg, Value: "user", Sub: "id"}, "}"},
		{"{id: 맥락[\"u\"][\"id\"], e: {}}}", ast.DoArg{Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "id", Kind: ast.CtxArg, Value: "u", Sub: "id"}, {Name: "e", Kind: ast.ObjectArg}}}, "}"},
		{"[1, \"a\", [], {b: 2}] 로", ast.DoArg{Kind: ast.ArrayArg, Items: []ast.DoArg{{Kind: ast.NumberArg, Value: "1"}, {Kind: ast.StringArg, Value: "a"}, {Kind: ast.ArrayArg}, {Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "b", Kind: ast.NumberArg, Value: "2"}}}}}, " 로"},
	}
	for _, c := range ok {
		got, rest, err := parseDoArgValueKo(c.in, 1, 1+len(c.in), "t.md")
		zeroPosKo(&got)
		if err != nil || !reflect.DeepEqual(got, c.want) || rest != c.rest {
			t.Errorf("%q = %+v, %q, %v", c.in, got, rest, err)
		}
	}
	for _, in := range []string{"\"open", "1.", "tru", "맥락[\"a\"][\"b\"][\"c\"]", "{a: 1", "[1 2]", "{a: [1}"} {
		if _, _, err := parseDoArgValueKo(in, 1, 1+len(in), "t.md"); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}
