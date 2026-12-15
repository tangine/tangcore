//ff:func feature=tango type=analyzer control=sequence
//ff:what TestClosureCheckOnly — an endpoint without do statements yields an empty, non-nil summary
package effects

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestClosureCheckOnly checks that an endpoint with no do statement — here
// one with only a legacy `check` clause on a case that carries a legacy do
// edge — yields an empty, non-nil effect summary.
func TestClosureCheckOnly(t *testing.T) {
	doc := &ast.Document{
		Cases: []ast.Case{{Name: "x", Execs: []ast.Exec{
			{Kind: ast.DoExec, Func: &ast.Ref{Alias: "f", Name: "act"}, Node: "a"},
		}}},
		Provides: []ast.Endpoint{{Name: "peek", Checks: []string{"x"}}},
	}
	entries, err := Closure(doc, "peek")
	if err != nil {
		t.Fatalf("Closure: %v", err)
	}
	if entries == nil || len(entries) != 0 {
		t.Errorf("Closure(peek) = %+v, want empty slice", entries)
	}
}
