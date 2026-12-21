//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestParseArgObject — empty and nested objects, and the field/separator errors
package parser

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestParseArgObject checks that parseArgObject (called after '{') reads an
// empty object, fields with nested values in order (keeping a duplicate name
// for validate), and rejects a bad field, a missing separator, a trailing
// comma, and a missing '}'.
func TestParseArgObject(t *testing.T) {
	if items, rest, err := parseArgObject(" } x", textAt{line: 1}, "t.md"); err != nil || items != nil || rest != " x" {
		t.Errorf("empty = %+v, %q, %v", items, rest, err)
	}
	want := []ast.DoArg{
		{Name: "a-b", Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "c", Kind: ast.ArrayArg}}},
		{Name: "a-b", Kind: ast.NumberArg, Value: "7"},
	}
	if items, rest, err := parseArgObject("a-b: {c: []}, a-b: 7}]", textAt{line: 1}, "t.md"); err != nil || !reflect.DeepEqual(items, want) || rest != "]" {
		t.Errorf("nested = %+v, %q, %v", items, rest, err)
	}
	for _, in := range []string{"1: 2}", "a: 1 b: 2}", "a: 1,}", "a: 1"} {
		if _, _, err := parseArgObject(in, textAt{line: 1}, "t.md"); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}
