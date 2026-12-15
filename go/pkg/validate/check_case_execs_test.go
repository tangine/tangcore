//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what TestCheckCaseExecs — every do/undo/run held by a case is rejected at its line; a judging-only case passes
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestCheckCaseExecs(t *testing.T) {
	clean := &ast.Document{Path: "c.md", Cases: []ast.Case{{Name: "pure", Nodes: []ast.Node{{Name: "a"}}}}}
	if errs := checkCaseExecs(clean); len(errs) != 0 {
		t.Fatalf("judging-only case rejected: %v", errs)
	}

	doc := &ast.Document{Path: "c.md", Cases: []ast.Case{
		{Name: "pure"},
		{Name: "x", Execs: []ast.Exec{
			{Kind: ast.DoExec, Func: &ast.Ref{Name: "f"}, Node: "a", Line: 4},
			{Kind: ast.UndoExec, Func: &ast.Ref{Name: "g"}, Node: "a", Line: 5},
			{Kind: ast.RunExec, Case: "pure", Node: "a", Line: 6},
		}},
	}}
	errs := checkCaseExecs(doc)
	want := []string{
		`c.md:4: case "x": a case only judges; do statements are not allowed in a case (write do in a provides body)`,
		`c.md:5: case "x": a case only judges; undo statements are not allowed in a case (write do in a provides body)`,
		`c.md:6: case "x": a case only judges; run statements are not allowed in a case (write do in a provides body)`,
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
