//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestRenderDoArgValue — each scalar kind, nested object/array values, and quote, non-digit number, stray items/sub, and unknown-kind errors
package en

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestRenderDoArgValue checks the scalar renderings, nested objects and
// arrays (including empty ones), and that a quote in a ctx key or string, a
// number that is not plain digits, items on a scalar, a sub or value on an
// object/array, and an unknown kind are errors.
func TestRenderDoArgValue(t *testing.T) {
	ok := []struct {
		a    ast.DoArg
		want string
	}{
		{ast.DoArg{Name: "a", Kind: ast.CtxArg, Value: "k"}, "ctx[\"k\"]"},
		{ast.DoArg{Name: "a", Kind: ast.StringArg, Value: "s"}, "\"s\""},
		{ast.DoArg{Name: "a", Kind: ast.NumberArg, Value: "12"}, "12"},
		{ast.DoArg{Name: "a", Kind: ast.NumberArg, Value: "-1.5e3"}, "-1.5e3"},
		{ast.DoArg{Name: "a", Kind: ast.BoolArg, Value: "true"}, "true"},
		{ast.DoArg{Name: "a", Kind: ast.NullArg}, "null"},
		{ast.DoArg{Name: "a", Kind: ast.StringArg, Value: "a\"b\n<"}, "\"a\\\"b\\n<\""},
		{ast.DoArg{Name: "a", Kind: ast.CtxArg, Value: "u", Sub: "id"}, "ctx[\"u\"][\"id\"]"},
		{ast.DoArg{Name: "a", Kind: ast.ObjectArg}, "{}"},
		{ast.DoArg{Name: "a", Kind: ast.ArrayArg}, "[]"},
		{ast.DoArg{Name: "a", Kind: ast.ObjectArg, Items: []ast.DoArg{
			{Name: "id", Kind: ast.CtxArg, Value: "u", Sub: "id"},
			{Name: "tags", Kind: ast.ArrayArg, Items: []ast.DoArg{{Kind: ast.StringArg, Value: "x"}, {Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "n", Kind: ast.NumberArg, Value: "1"}}}}},
		}}, "{id: ctx[\"u\"][\"id\"], tags: [\"x\", {n: 1}]}"},
	}
	for _, c := range ok {
		if got, err := renderDoArgValue(c.a); err != nil || got != c.want {
			t.Errorf("%+v = %q, %v, want %q", c.a, got, err, c.want)
		}
	}
	for _, a := range []ast.DoArg{
		{Name: "a", Kind: ast.CtxArg, Value: "k\""},
		{Name: "a", Kind: ast.NumberArg, Value: "007"},
		{Name: "a", Kind: ast.NumberArg, Value: ""},
		{Name: "a", Kind: ast.BoolArg, Value: "yes"},
		{Name: "a", Kind: ast.NullArg, Value: "x"},
		{Name: "a", Kind: "date", Value: "x"},
		{Name: "a", Kind: ast.CtxArg, Value: ""},
		{Name: "a", Kind: ast.StringArg, Value: "s", Sub: "x"},
		{Name: "a", Kind: ast.StringArg, Value: "s", Items: []ast.DoArg{{Kind: ast.NumberArg, Value: "1"}}},
		{Name: "a", Kind: ast.ObjectArg, Value: "v"},
		{Name: "a", Kind: ast.ArrayArg, Sub: "s"},
	} {
		if _, err := renderDoArgValue(a); err == nil {
			t.Errorf("%+v: expected error", a)
		}
	}
}
