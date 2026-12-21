//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what TestDoInSpecExpr — every argument becomes Value (argValueExpr): a top-level and a nested ctx reference alike as tangine.CtxRef
package gen

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestDoInSpecExpr covers each argument kind.
func TestDoInSpecExpr(t *testing.T) {
	cases := []struct {
		a    ast.DoArg
		want string
	}{
		{ast.DoArg{Name: "list", Kind: ast.CtxArg, Value: "exam-list"}, `tangine.InSpec{Name: "list", Value: tangine.CtxRef{Path: []string{"exam-list"}}}`},
		{ast.DoArg{Name: "message", Kind: ast.StringArg, Value: "exam_close"}, `tangine.InSpec{Name: "message", Value: "exam_close"}`},
		{ast.DoArg{Name: "code", Kind: ast.NumberArg, Value: "403"}, `tangine.InSpec{Name: "code", Value: int64(403)}`},
		{ast.DoArg{Name: "claims", Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "id", Kind: ast.CtxArg, Value: "user", Sub: "id"}}},
			`tangine.InSpec{Name: "claims", Value: map[string]any{"id": tangine.CtxRef{Path: []string{"user", "id"}}}}`},
	}
	for _, c := range cases {
		if got := doInSpecExpr(c.a); got != c.want {
			t.Errorf("doInSpecExpr(%+v) = %s, want %s", c.a, got, c.want)
		}
	}
}
