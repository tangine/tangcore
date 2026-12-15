//ff:func feature=tango type=codegen control=iteration dimension=1
//ff:what TestDoInSpecExpr — every argument becomes Value (argValueExpr): a top-level and a nested ctx reference alike as toulmin.CtxRef
package gen

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestDoInSpecExpr covers each argument kind.
func TestDoInSpecExpr(t *testing.T) {
	cases := []struct {
		a    ast.DoArg
		want string
	}{
		{ast.DoArg{Name: "list", Kind: ast.CtxArg, Value: "exam-list"}, `toulmin.InSpec{Name: "list", Value: toulmin.CtxRef{Path: []string{"exam-list"}}}`},
		{ast.DoArg{Name: "message", Kind: ast.StringArg, Value: "exam_close"}, `toulmin.InSpec{Name: "message", Value: "exam_close"}`},
		{ast.DoArg{Name: "code", Kind: ast.NumberArg, Value: "403"}, `toulmin.InSpec{Name: "code", Value: int64(403)}`},
		{ast.DoArg{Name: "claims", Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "id", Kind: ast.CtxArg, Value: "user", Sub: "id"}}},
			`toulmin.InSpec{Name: "claims", Value: map[string]any{"id": toulmin.CtxRef{Path: []string{"user", "id"}}}}`},
	}
	for _, c := range cases {
		if got := doInSpecExpr(c.a); got != c.want {
			t.Errorf("doInSpecExpr(%+v) = %s, want %s", c.a, got, c.want)
		}
	}
}
