//ff:func feature=tangdown type=engine control=sequence
//ff:what TestCompileDoc — tests host binding, doc-local bare resolution, unresolved errors and determinism
package eval

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestCompileDoc(t *testing.T) {
	res := hostResolver()
	t.Run("DocLocalBareFunctionFirst", func(t *testing.T) {
		// A uses bare B; B is a doc rule the host does not know.
		doc := &ast.Document{Path: "d.md", Rules: []ast.InlineRule{
			{Name: "B", Using: &ast.Ref{Alias: "x", Name: "Has"}, Line: 1},
			{Name: "A", Using: &ast.Ref{Name: "B"}, Line: 2},
		}}
		out, err := CompileDoc(doc, res)
		if err != nil {
			t.Fatalf("compile: %v", err)
		}
		if b, ev := out["A"](testCtx(), nil); b != 1 || ev != "1" {
			t.Fatalf("A should hold through B, got %v %v", b, ev)
		}
	})
	t.Run("UnresolvedBareError", func(t *testing.T) {
		doc := &ast.Document{Rules: []ast.InlineRule{{Name: "A", Using: &ast.Ref{Name: "ghost"}}}}
		if _, err := CompileDoc(doc, res); err == nil {
			t.Fatal("expected error for an unresolved bare function")
		}
	})
	t.Run("NoHostFunction", func(t *testing.T) {
		doc := &ast.Document{Rules: []ast.InlineRule{{Name: "A"}}}
		if _, err := CompileDoc(doc, res); err == nil {
			t.Fatal("expected error for a rule without a host function")
		}
	})
	t.Run("Determinism", func(t *testing.T) {
		doc := &ast.Document{Rules: []ast.InlineRule{{Name: "A", Using: &ast.Ref{Alias: "x", Name: "Has"}}}}
		out, err := CompileDoc(doc, res)
		if err != nil {
			t.Fatalf("compile: %v", err)
		}
		b1, e1 := out["A"](testCtx(), nil)
		b2, e2 := out["A"](testCtx(), nil)
		if b1 != 1 || b1 != b2 || !reflect.DeepEqual(e1, e2) {
			t.Fatalf("non-deterministic: (%v,%v) vs (%v,%v)", b1, e1, b2, e2)
		}
	})
}
