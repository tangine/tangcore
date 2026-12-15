//ff:func feature=tango type=codegen control=iteration dimension=1
//ff:what TestHasNestedCtxRef — a top-level ctx ref and literal-only values do not count; a ctx ref at any nested depth does

//go:build ignore

package gen

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestHasNestedCtxRef(t *testing.T) {
	cases := []struct {
		a    ast.DoArg
		want bool
	}{
		{ast.DoArg{Kind: ast.CtxArg, Value: "k"}, false},
		{ast.DoArg{Kind: ast.ObjectArg, Items: []ast.DoArg{{Kind: ast.StringArg, Value: "s"}, {Kind: ast.ArrayArg}}}, false},
		{ast.DoArg{Kind: ast.ObjectArg, Items: []ast.DoArg{{Kind: ast.CtxArg, Value: "k"}}}, true},
		{ast.DoArg{Kind: ast.ArrayArg, Items: []ast.DoArg{{Kind: ast.ObjectArg, Items: []ast.DoArg{{Kind: ast.CtxArg, Value: "k", Sub: "s"}}}}}, true},
	}
	for _, c := range cases {
		if got := hasNestedCtxRef(c.a); got != c.want {
			t.Errorf("hasNestedCtxRef(%+v) = %v, want %v", c.a, got, c.want)
		}
	}
}
