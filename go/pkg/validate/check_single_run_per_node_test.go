//ff:func feature=tangdown type=validator control=sequence
//ff:what TestCheckSingleRunPerNode — a second run on one node is reported; runs on distinct nodes and do edges are not
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestCheckSingleRunPerNode(t *testing.T) {
	doc := &ast.Document{Path: "x.geul", Cases: []ast.Case{{Name: "c", Execs: []ast.Exec{
		{Kind: ast.DoExec, Node: "a"},
		{Kind: ast.RunExec, Node: "a", Case: "d1"},
		{Kind: ast.RunExec, Node: "b", Case: "d2"},
		{Kind: ast.RunExec, Node: "a", Case: "d3", Line: 9},
	}}}}
	errs := checkSingleRunPerNode(doc)
	want := `x.geul:9: case "c": node "a" already runs case "d1"; a node can run at most one case (split the trigger node to also run "d3")`
	if len(errs) != 1 || errs[0].Error() != want {
		t.Fatalf("got %v", errs)
	}
}
