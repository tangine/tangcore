//ff:func feature=tango type=analyzer control=sequence
//ff:what TestClosureUnknownCaseNested — a legacy case run edge to an absent case is not followed, so it is no error
package effects

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestClosureUnknownCaseNested checks that a legacy run edge inside a case
// targeting a nonexistent case no longer makes Closure fail: case execution
// statements are not part of the effect summary.
func TestClosureUnknownCaseNested(t *testing.T) {
	doc := &ast.Document{
		Cases: []ast.Case{{Name: "root", Execs: []ast.Exec{
			{Kind: ast.DoExec, Func: &ast.Ref{Name: "f"}, Node: "n1"},
			{Kind: ast.RunExec, Case: "missing", Node: "n1"},
		}}},
		Provides: []ast.Endpoint{{Name: "start", Runs: []string{"root"}}},
	}
	entries, err := Closure(doc, "start")
	if err != nil || len(entries) != 0 {
		t.Fatalf("Closure(start) = %+v, %v; want empty, nil", entries, err)
	}
}
