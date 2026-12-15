//ff:func feature=tango type=codegen control=iteration dimension=1
//ff:what TestDoCallExpr — local and qualified do/undo calls pass the given ctx expression and their backing; a keyword alias uses its import name
package gen

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestDoCallExpr checks that a do or undo edge calls its host function in the
// func(toulmin.Context, toulmin.Backing) error signature with its backing (nil when it has none), for a
// local and an alias-qualified reference.
func TestDoCallExpr(t *testing.T) {
	cases := []struct {
		e    ast.Exec
		want string
	}{
		{ast.Exec{Kind: ast.DoExec, Func: &ast.Ref{Name: "doWork"}}, "doWork(ctx, nil)"},
		{ast.Exec{Kind: ast.UndoExec, Func: &ast.Ref{Alias: "math", Name: "Reset"}}, "math.Reset(ctx, nil)"},
		{ast.Exec{Kind: ast.DoExec, Func: &ast.Ref{Alias: "error", Name: "Response"}}, "errorpkg.Response(ctx, nil)"},
		{ast.Exec{Kind: ast.DoExec, Func: &ast.Ref{Alias: "error", Name: "Response"}, Args: []ast.DoArg{{Name: "code", Kind: ast.NumberArg, Value: "403"}}}, "errorpkg.Response(ctx, toulmin.Backing{toulmin.InSpec{Name: \"code\", Value: int64(403)}})"},
	}
	for _, c := range cases {
		if got := doCallExpr(c.e, "ctx"); got != c.want {
			t.Errorf("doCallExpr(%+v) = %s, want %s", c.e, got, c.want)
		}
	}
}
