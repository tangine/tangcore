//ff:func feature=tango type=codegen control=iteration dimension=1
//ff:what TestArgValueExpr — string, int64/float64 number, bool, nil, ctx reference as toulmin.CtxRef (1 and 2 steps), object and array values render as Go expressions
package gen

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestArgValueExpr(t *testing.T) {
	cases := []struct {
		a    ast.DoArg
		want string
	}{
		{ast.DoArg{Kind: ast.StringArg, Value: `a"b`}, `"a\"b"`},
		{ast.DoArg{Kind: ast.NumberArg, Value: "7"}, `int64(7)`},
		{ast.DoArg{Kind: ast.NumberArg, Value: "-1.5e3"}, `float64(-1500)`},
		{ast.DoArg{Kind: ast.BoolArg, Value: "false"}, `false`},
		{ast.DoArg{Kind: ast.NullArg}, `nil`},
		{ast.DoArg{Kind: ast.CtxArg, Value: "user"}, `toulmin.CtxRef{Path: []string{"user"}}`},
		{ast.DoArg{Kind: ast.CtxArg, Value: "user", Sub: "id"}, `toulmin.CtxRef{Path: []string{"user", "id"}}`},
		{ast.DoArg{Kind: ast.ObjectArg}, `map[string]any{}`},
		{ast.DoArg{Kind: ast.ArrayArg}, `[]any{}`},
		{ast.DoArg{Kind: ast.ObjectArg, Items: []ast.DoArg{
			{Name: "id", Kind: ast.CtxArg, Value: "user", Sub: "id"},
			{Name: "items", Kind: ast.ArrayArg, Items: []ast.DoArg{
				{Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "a", Kind: ast.NumberArg, Value: "1"}}},
				{Kind: ast.StringArg, Value: "x"},
			}},
		}}, `map[string]any{"id": toulmin.CtxRef{Path: []string{"user", "id"}}, "items": []any{map[string]any{"a": int64(1)}, "x"}}`},
	}
	for _, c := range cases {
		if got := argValueExpr(c.a); got != c.want {
			t.Errorf("argValueExpr(%+v) = %s, want %s", c.a, got, c.want)
		}
	}
}
