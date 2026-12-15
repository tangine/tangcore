//ff:func feature=tango type=codegen control=sequence
//ff:what TestDoSpecsExpr — nil without arguments/outputs; InSpec per argument then OutSpec per output otherwise
package gen

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestDoSpecsExpr checks the nil form, an arguments-only form and the full
// form with a top-level and a nested ctx reference (both toulmin.CtxRef) and
// two outputs in source order.
func TestDoSpecsExpr(t *testing.T) {
	if got := doSpecsExpr(ast.Exec{}); got != "nil" {
		t.Errorf("empty = %s", got)
	}
	args := ast.Exec{Args: []ast.DoArg{{Name: "code", Kind: ast.NumberArg, Value: "403"}}}
	if got, want := doSpecsExpr(args), `toulmin.Backing{toulmin.InSpec{Name: "code", Value: int64(403)}}`; got != want {
		t.Errorf("args = %s, want %s", got, want)
	}
	full := ast.Exec{
		Args: []ast.DoArg{{Name: "session-id", Kind: ast.CtxArg, Value: "me", Sub: "sid"},
			{Name: "ids", Kind: ast.ArrayArg, Items: []ast.DoArg{{Kind: ast.CtxArg, Value: "me"}}}},
		Outputs: []ast.DoOutput{{Key: "user", Sub: "token", Name: "token-hash"}, {Key: "mt", Name: "token"}},
	}
	want := `toulmin.Backing{toulmin.InSpec{Name: "session-id", Value: toulmin.CtxRef{Path: []string{"me", "sid"}}}, toulmin.InSpec{Name: "ids", Value: []any{toulmin.CtxRef{Path: []string{"me"}}}}, ` +
		`toulmin.OutSpec{Name: "token-hash", Path: []string{"user", "token"}}, toulmin.OutSpec{Name: "token", Path: []string{"mt"}}}`
	if got := doSpecsExpr(full); got != want {
		t.Errorf("full = %s, want %s", got, want)
	}
	if got, want := doSpecsExpr(ast.Exec{Outputs: []ast.DoOutput{{Key: "total", Name: "total"}}}), `toulmin.Backing{toulmin.OutSpec{Name: "total", Path: []string{"total"}}}`; got != want {
		t.Errorf("output only = %s, want %s", got, want)
	}
}
