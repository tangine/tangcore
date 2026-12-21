//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestRenderDoArgValueKo — each value kind incl. objects/arrays, and quote, non-digit number, scalar-on-container, and unknown-kind errors
package ko

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestRenderDoArgValueKo checks the renderings of every kind (nested and empty
// objects/arrays included) and that a quote in a ctx key or string, a number
// that is not plain digits, a Value or Sub on an object/array, and an unknown
// kind are errors.
func TestRenderDoArgValueKo(t *testing.T) {
	ok := []struct {
		a    ast.DoArg
		want string
	}{
		{ast.DoArg{Name: "a", Kind: ast.CtxArg, Value: "k"}, "맥락[\"k\"]"},
		{ast.DoArg{Name: "a", Kind: ast.StringArg, Value: "s"}, "\"s\""},
		{ast.DoArg{Name: "a", Kind: ast.NumberArg, Value: "12"}, "12"},
		{ast.DoArg{Name: "a", Kind: ast.NumberArg, Value: "-0.5"}, "-0.5"},
		{ast.DoArg{Name: "a", Kind: ast.BoolArg, Value: "false"}, "false"},
		{ast.DoArg{Name: "a", Kind: ast.NullArg}, "null"},
		{ast.DoArg{Name: "a", Kind: ast.StringArg, Value: "q\""}, "\"q\\\"\""},
		{ast.DoArg{Name: "a", Kind: ast.CtxArg, Value: "u", Sub: "id"}, "맥락[\"u\"][\"id\"]"},
		{ast.DoArg{Name: "a", Kind: ast.ObjectArg}, "{}"},
		{ast.DoArg{Name: "a", Kind: ast.ArrayArg}, "[]"},
		{ast.DoArg{Name: "a", Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "id", Kind: ast.CtxArg, Value: "u"}, {Name: "l", Kind: ast.ArrayArg, Items: []ast.DoArg{{Kind: ast.NumberArg, Value: "1"}, {Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "x", Kind: ast.StringArg, Value: "y"}}}}}}},
			"{id: 맥락[\"u\"], l: [1, {x: \"y\"}]}"},
	}
	for _, c := range ok {
		if got, err := renderDoArgValueKo(c.a); err != nil || got != c.want {
			t.Errorf("%+v = %q, %v", c.a, got, err)
		}
	}
	for _, a := range []ast.DoArg{
		{Name: "a", Kind: ast.CtxArg, Value: "k\""},
		{Name: "a", Kind: ast.NumberArg, Value: "1."},
		{Name: "a", Kind: ast.NumberArg, Value: ""},
		{Name: "a", Kind: ast.BoolArg, Value: "1"},
		{Name: "a", Kind: "date", Value: "x"},
		{Name: "a", Kind: ast.CtxArg, Value: ""},
		{Name: "a", Kind: ast.StringArg, Value: "s", Sub: "x"},
		{Name: "a", Kind: ast.ObjectArg, Value: "x"},
		{Name: "a", Kind: ast.ArrayArg, Sub: "x"},
	} {
		if _, err := renderDoArgValueKo(a); err == nil {
			t.Errorf("%+v: expected error", a)
		}
	}
}
