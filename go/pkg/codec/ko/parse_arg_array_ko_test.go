//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestParseArgArrayKo — empty, scalar, nested and object-element arrays, rest handoff, and the malformed-array errors
package ko

import (
	"reflect"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestParseArgArrayKo checks that parseArgArrayKo reads '[]' (nil elements),
// scalar and ctx-reference elements, nested arrays and object elements with any
// spacing, and hands back the text after ']'; a missing ',' or ']', a trailing
// comma, and a bad element are errors.
func TestParseArgArrayKo(t *testing.T) {
	ok := []struct {
		in   string
		want []ast.DoArg
		rest string
	}{
		{"[] }", nil, " }"},
		{"[ 1 ,\"a\", 맥락[\"k\"] ]}", []ast.DoArg{{Kind: ast.NumberArg, Value: "1"}, {Kind: ast.StringArg, Value: "a"}, {Kind: ast.CtxArg, Value: "k"}}, "}"},
		{"[[2], {a: 3}]", []ast.DoArg{{Kind: ast.ArrayArg, Items: []ast.DoArg{{Kind: ast.NumberArg, Value: "2"}}}, {Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "a", Kind: ast.NumberArg, Value: "3"}}}}, ""},
	}
	for _, c := range ok {
		got, rest, err := parseArgArrayKo(c.in, 1, 1+len(c.in), "t.md")
		zeroPosKo(&got)
		if err != nil || !reflect.DeepEqual(got, c.want) || rest != c.rest {
			t.Errorf("%q = %+v, %q, %v", c.in, got, rest, err)
		}
	}
	for _, in := range []string{"[", "[1", "[1 2]", "[1,]", "[x]"} {
		if _, _, err := parseArgArrayKo(in, 1, 1+len(in), "t.md"); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}
