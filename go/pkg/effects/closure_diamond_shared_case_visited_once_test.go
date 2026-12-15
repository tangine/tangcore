//ff:func feature=tango type=analyzer control=sequence
//ff:what TestClosureDiamondSharedCaseVisitedOnce — a legacy run diamond over cases is no longer followed (cases only judge)
package effects

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestClosureDiamondSharedCaseVisitedOnce keeps the previous diamond fixture
// (an endpoint's legacy Runs reaching a shared case through two cases' run
// edges) and checks that Closure no longer walks it: cases only judge, so the
// summary is the endpoint's own do statements — none here.
func TestClosureDiamondSharedCaseVisitedOnce(t *testing.T) {
	ref := &ast.Ref{Name: "shared"}
	doc := &ast.Document{
		Cases: []ast.Case{
			{Name: "top1", Execs: []ast.Exec{{Kind: ast.RunExec, Case: "shared", Node: "n1"}}},
			{Name: "top2", Execs: []ast.Exec{{Kind: ast.RunExec, Case: "shared", Node: "n1"}}},
			{Name: "shared", Execs: []ast.Exec{{Kind: ast.DoExec, Func: ref, Node: "n1"}}},
		},
		Provides: []ast.Endpoint{{Name: "start", Runs: []string{"top1", "top2"}}},
	}
	entries, err := Closure(doc, "start")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if entries == nil || len(entries) != 0 {
		t.Fatalf("Closure(start) = %+v, want empty slice", entries)
	}
}
