//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestParseArgArray — empty and nested arrays, and the element/separator errors
package parser

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestParseArgArray checks that parseArgArray (called after '[') reads an
// empty array, scalar/object/array elements in order, and rejects a bad
// element, a missing separator, a trailing comma, and a missing ']'.
func TestParseArgArray(t *testing.T) {
	if items, rest, err := parseArgArray(" ] x", textAt{line: 1}, "t.md"); err != nil || items != nil || rest != " x" {
		t.Errorf("empty = %+v, %q, %v", items, rest, err)
	}
	want := []ast.DoArg{
		{Kind: ast.NumberArg, Value: "1"},
		{Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "a", Kind: ast.CtxArg, Value: "x"}}},
		{Kind: ast.ArrayArg, Items: []ast.DoArg{{Kind: ast.StringArg, Value: "s"}}},
	}
	if items, rest, err := parseArgArray("1, {a: ctx[\"x\"]} ,[\"s\"]]}", textAt{line: 1}, "t.md"); err != nil || !reflect.DeepEqual(items, want) || rest != "}" {
		t.Errorf("nested = %+v, %q, %v", items, rest, err)
	}
	for _, in := range []string{"1, x]", "1 2]", "1,]", "1"} {
		if _, _, err := parseArgArray(in, textAt{line: 1}, "t.md"); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}
