//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what TestCheckEndpointExecs — legacy run/check, undo/run statements, unless with a gate, and unconditional unless/gate are rejected in provides and internal bodies; plain, gated and unconditional do pass
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestCheckEndpointExecs(t *testing.T) {
	f := &ast.Ref{Name: "f"}
	gate := &ast.Certainty{Op: "at least", Percent: 75}
	valid := []ast.Exec{
		{Kind: ast.DoExec, Func: f, Node: "c", Line: 2},
		{Kind: ast.DoExec, Func: f, Node: "c", Certainty: gate, Line: 3},
		{Kind: ast.DoExec, Func: f, Node: "c", Unless: true, Line: 4},
		{Kind: ast.DoExec, Func: f, Once: true, Line: 5},
	}
	clean := &ast.Document{Path: "p.md",
		Provides:  []ast.Endpoint{{Name: "ok", Line: 1, Execs: valid}},
		Internals: []ast.Internal{{Kind: ast.EveryTick, Line: 6, Execs: valid}},
	}
	if errs := checkEndpointExecs(clean); len(errs) != 0 {
		t.Fatalf("valid bodies rejected: %v", errs)
	}

	doc := &ast.Document{Path: "p.md",
		Provides: []ast.Endpoint{
			{Name: "runs", Runs: []string{"c"}, Line: 5},
			{Name: "checks", Checks: []string{"c"}, Line: 6},
			{Name: "bad", Line: 7, Execs: []ast.Exec{
				{Kind: ast.UndoExec, Func: f, Node: "c", Line: 8},
				{Kind: ast.RunExec, Case: "c", Node: "c", Line: 9},
				{Kind: ast.DoExec, Func: f, Node: "c", Unless: true, Certainty: gate, Line: 10},
			}},
		},
		Internals: []ast.Internal{
			{Kind: ast.EveryTick, Runs: []string{"c"}, Line: 11},
			{Kind: ast.OnEvent, Checks: []string{"c"}, Line: 12, Execs: []ast.Exec{
				{Kind: ast.DoExec, Func: f, Unless: true, Line: 13},
				{Kind: ast.DoExec, Func: f, Certainty: gate, Line: 14},
			}},
		},
	}
	errs := checkEndpointExecs(doc)
	want := []string{
		`p.md:5: provides "runs": run/check statements are not accepted in a body; name the case in a do statement's condition`,
		`p.md:6: provides "checks": run/check statements are not accepted in a body; name the case in a do statement's condition`,
		`p.md:11: internal line 11: run/check statements are not accepted in a body; name the case in a do statement's condition`,
		`p.md:12: internal line 12: run/check statements are not accepted in a body; name the case in a do statement's condition`,
		`p.md:8: provides "bad": undo statements are not accepted in a body`,
		`p.md:9: provides "bad": run statements are not accepted in a body`,
		"p.md:10: provides \"bad\": do unless `c` carries a certainty gate, which unless does not take",
		`p.md:13: internal line 12: unconditional do is marked unless; unless needs a condition case`,
		`p.md:14: internal line 12: unconditional do carries a certainty gate; a certainty gate needs a condition case`,
	}
	if len(errs) != len(want) {
		t.Fatalf("got %v, want %d errors", errs, len(want))
	}
	for i, w := range want {
		if errs[i].Error() != w {
			t.Errorf("errs[%d] = %q, want %q", i, errs[i], w)
		}
	}
}
