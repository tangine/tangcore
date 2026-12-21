//ff:func feature=tangdown type=parser control=sequence
//ff:what TestRenderDoTail — renderDoTail joins the with and into clauses and propagates their errors
package en

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestRenderDoTail covers the plain, full and both error paths.
func TestRenderDoTail(t *testing.T) {
	if got, err := renderDoTail(ast.Exec{}); err != nil || got != "" {
		t.Errorf("empty = %q, %v", got, err)
	}
	full := ast.Exec{
		Args:    []ast.DoArg{{Name: "n", Kind: ast.NumberArg, Value: "1"}},
		Outputs: []ast.DoOutput{{Name: "t", Key: "mt"}},
	}
	if got, err := renderDoTail(full); err != nil || got != ` with {n: 1} into {t: ctx["mt"]}` {
		t.Errorf("full = %q, %v", got, err)
	}
	if _, err := renderDoTail(ast.Exec{Args: []ast.DoArg{{Kind: ast.NumberArg, Value: "1"}}, Outputs: []ast.DoOutput{{Name: "t", Key: "mt"}}}); err == nil {
		t.Error("unnamed argument: expected error")
	}
	if _, err := renderDoTail(ast.Exec{Outputs: []ast.DoOutput{{Key: "mt"}}}); err == nil {
		t.Error("unnamed output: expected error")
	}
}
