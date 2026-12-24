//ff:func feature=tangdown type=validator control=sequence
//ff:what TestCertaintyGateWarnings — never-passing and always-passing gates on case edges and provides/internal-body do statements warn; ungated and in-range gates stay silent
package validate

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestCertaintyGateWarnings(t *testing.T) {
	doc := &ast.Document{Path: "g.md", Cases: []ast.Case{{
		Name: "c",
		Execs: []ast.Exec{
			{Kind: ast.DoExec, Node: "n"},
			{Kind: ast.DoExec, Node: "n", Certainty: &ast.Certainty{Op: "at least", Percent: 75}},
			{Kind: ast.DoExec, Node: "n", Certainty: &ast.Certainty{Op: "at most", Percent: 50}, Line: 4},
			{Kind: ast.DoExec, Node: "n", Certainty: &ast.Certainty{Op: "at least", Percent: 40}, Line: 5},
		},
	}}, Provides: []ast.Endpoint{{
		Name: "p",
		Execs: []ast.Exec{
			{Kind: ast.DoExec, Node: "c"},
			{Kind: ast.DoExec, Node: "c", Certainty: &ast.Certainty{Op: "above", Percent: 100}, Line: 9},
		},
	}}, Internals: []ast.Internal{{
		Line: 10,
		Execs: []ast.Exec{
			{Kind: ast.DoExec, Node: "c", Certainty: &ast.Certainty{Op: "at most", Percent: 30}, Line: 11},
		},
	}}}
	w := certaintyGateWarnings(doc)
	if len(w) != 4 {
		t.Fatalf("got %v, want 4 warnings", w)
	}
	if !strings.HasPrefix(w[:1].Error(), "g.md:4: warning:") || !strings.Contains(w[:1].Error(), "'if at most 50% certain' never passes") {
		t.Errorf("w[0] = %q", w[:1].Error())
	}
	if !strings.HasPrefix(w[1:2].Error(), "g.md:5: warning:") || !strings.Contains(w[1:2].Error(), "'if at least 40% certain' always passes") {
		t.Errorf("w[1] = %q", w[1:2].Error())
	}
	if !strings.HasPrefix(w[2:3].Error(), `g.md:9: warning: provides "p" gate 'if above 100% certain' never passes`) {
		t.Errorf("w[2] = %q", w[2:3].Error())
	}
	if !strings.HasPrefix(w[3:4].Error(), `g.md:11: warning: internal line 10 gate 'if at most 30% certain' never passes`) {
		t.Errorf("w[3] = %q", w[3:4].Error())
	}
}
