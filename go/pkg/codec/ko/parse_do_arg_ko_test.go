//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestParseDoArgKo — ctx, string, and number arguments, and the name/colon/value errors
package ko

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestParseDoArgKo checks that parseDoArgKo reads `name: value` with a ctx
// reference, a JSON scalar (string, number, true/false, null), or a nested
// object (spacing around ':' optional), and rejects a missing name or ':', a
// malformed literal (an unquoted word, tru, a bare sign), an unterminated string, and the EN spelling ctx[...].
func TestParseDoArgKo(t *testing.T) {
	ok := []struct {
		in   string
		want ast.DoArg
		rest string
	}{
		{"list: 맥락[\"list\"], x", ast.DoArg{Name: "list", Kind: ast.CtxArg, Value: "list"}, ", x"},
		{" 열쇠 :\"money\"}", ast.DoArg{Name: "열쇠", Kind: ast.StringArg, Value: "money"}, "}"},
		{"n_2: 42 }", ast.DoArg{Name: "n_2", Kind: ast.NumberArg, Value: "42"}, " }"},
		{"a: true}", ast.DoArg{Name: "a", Kind: ast.BoolArg, Value: "true"}, "}"},
		{"a: null}", ast.DoArg{Name: "a", Kind: ast.NullArg}, "}"},
		{"a: -1}", ast.DoArg{Name: "a", Kind: ast.NumberArg, Value: "-1"}, "}"},
		{"a: 1.5}", ast.DoArg{Name: "a", Kind: ast.NumberArg, Value: "1.5"}, "}"},
		{"claims-x: {id: 1} }", ast.DoArg{Name: "claims-x", Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "id", Kind: ast.NumberArg, Value: "1"}}}, " }"},
	}
	for _, c := range ok {
		got, rest, err := parseDoArgKo(c.in, 1, 1+len(c.in), "t.md")
		zeroPosKo(&got)
		if err != nil || !reflect.DeepEqual(got, c.want) || rest != c.rest {
			t.Errorf("%q = %+v, %q, %v", c.in, got, rest, err)
		}
	}
	for _, in := range []string{
		": 1", "2a: 1", "list 맥락[\"list\"]", "a: tru", "a: -", "a: money", "a: \"money", "a: ctx[\"list\"]",
	} {
		if _, _, err := parseDoArgKo(in, 1, 1+len(in), "t.md"); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}
