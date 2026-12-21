//ff:func feature=tangdown type=parser control=sequence
//ff:what TestRenderDoWith — renderDoWith renders nothing, a with block, or propagates the object error
package en

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestRenderDoWith covers every branch of renderDoWith.
func TestRenderDoWith(t *testing.T) {
	if got, err := renderDoWith(nil); err != nil || got != "" {
		t.Errorf("none = %q, %v", got, err)
	}
	args := []ast.DoArg{{Name: "claims", Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "id", Kind: ast.CtxArg, Value: "user", Sub: "id"}}}}
	if got, err := renderDoWith(args); err != nil || got != ` with {claims: {id: ctx["user"]["id"]}}` {
		t.Errorf("nested = %q, %v", got, err)
	}
	if _, err := renderDoWith([]ast.DoArg{{Kind: ast.StringArg, Value: "x"}}); err == nil {
		t.Error("unnamed argument: expected error")
	}
}
