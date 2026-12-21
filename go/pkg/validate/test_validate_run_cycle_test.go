//ff:func feature=tangdown type=validator control=sequence
//ff:what TestValidateRunCycle — mutually run-cascading cases form a forbidden cycle
package validate

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestValidateRunCycle verifies that case `x` running `y` while `y` runs
// `x` back is rejected as a run cascade cycle. The parsers no longer accept a
// run inside a case, so the document is built by hand (an AST can still arrive
// that way, e.g. from a .geul stream); Validate also reports each run as a
// case execution statement.
func TestValidateRunCycle(t *testing.T) {
	doc := &ast.Document{Path: "run_cycle.md", Package: "p", Subject: "t", Cases: []ast.Case{
		{Name: "x", Line: 5, Nodes: []ast.Node{{Name: "a", Line: 6}},
			Execs: []ast.Exec{{Kind: ast.RunExec, Case: "y", Node: "a", Line: 7}}},
		{Name: "y", Line: 9, Nodes: []ast.Node{{Name: "b", Line: 10}},
			Execs: []ast.Exec{{Kind: ast.RunExec, Case: "x", Node: "b", Line: 11}}},
	}}
	err := Validate(doc)
	if err == nil {
		t.Fatal("expected run cascade cycle violation, got nil")
	}
	if !strings.Contains(err.Error(), "run cycle") {
		t.Errorf("error = %v, want mention of 'run cycle'", err)
	}
	if !strings.Contains(err.Error(), `run_cycle.md:7: case "x": a case only judges; run statements are not allowed in a case`) {
		t.Errorf("error = %v, want the case-execution rejection", err)
	}
}
