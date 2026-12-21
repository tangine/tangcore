//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestParseArgObjectKo — empty, flat, nested and kebab-keyed objects, rest handoff, and the malformed-object errors
package ko

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestParseArgObjectKo checks that parseArgObjectKo reads '{}' (nil fields), a
// flat object, a nested object with kebab-case keys and arrays, any spacing,
// and hands back the text after '}'; a missing name, ':', ',' or '}', a
// trailing comma, and a bad value are errors.
func TestParseArgObjectKo(t *testing.T) {
	ok := []struct {
		in   string
		want []ast.DoArg
		rest string
	}{
		{"{} 로", nil, " 로"},
		{" { } 로", nil, " 로"},
		{"{a: 1, b-c: \"x\"}을", []ast.DoArg{{Name: "a", Kind: ast.NumberArg, Value: "1"}, {Name: "b-c", Kind: ast.StringArg, Value: "x"}}, "을"},
		{"{claims:{user-id:맥락[\"u\"][\"id\"],items:[{a:1}]}}", []ast.DoArg{{Name: "claims", Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "user-id", Kind: ast.CtxArg, Value: "u", Sub: "id"}, {Name: "items", Kind: ast.ArrayArg, Items: []ast.DoArg{{Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "a", Kind: ast.NumberArg, Value: "1"}}}}}}}}, ""},
	}
	for _, c := range ok {
		got, rest, err := parseArgObjectKo(c.in, 1, 1+len(c.in), "t.md")
		zeroPosKo(&got)
		if err != nil || !reflect.DeepEqual(got, c.want) || rest != c.rest {
			t.Errorf("%q = %+v, %q, %v", c.in, got, rest, err)
		}
	}
	for _, in := range []string{"{", "{a: 1", "{a 1}", "{a: 1 b: 2}", "{a: 1,}", "{: 1}", "{a: x}"} {
		if _, _, err := parseArgObjectKo(in, 1, 1+len(in), "t.md"); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}
