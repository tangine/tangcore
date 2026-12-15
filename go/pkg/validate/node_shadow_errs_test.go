//ff:func feature=tango type=validator control=sequence
//ff:what TestNodeShadowErrs — a node shadowing a later registration or exec reference is reported in declaration order
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestNodeShadowErrs(t *testing.T) {
	idx := identIndex{defArg: map[string]string{}, rules: map[string]ast.InlineRule{}, cases: map[string]bool{}}
	c := ast.Case{Name: "c",
		Nodes: []ast.Node{{Name: "m", Line: 1, Using: &ast.Ref{Alias: "m", Name: "a"}}, {Name: "y graph", Line: 2}, {Name: "b", Line: 3, Using: &ast.Ref{Alias: "m", Name: "b"}}, {Name: "g", Line: 4}},
		Execs: []ast.Exec{{Kind: ast.RunExec, Case: "y", Node: "b"}, {Kind: ast.DoExec, Node: "b", Func: &ast.Ref{Name: "g"}}},
	}
	errs := nodeShadowErrs("x.geul", c, idx)
	want := []string{
		`x.geul:1: case "c": node "m" becomes Go variable "m", which shadows identifier "m" used later in the generated case builder`,
		`x.geul:2: case "c": node "y graph" becomes Go variable "yGraph", which shadows identifier "yGraph" used later in the generated case builder`,
	}
	if len(errs) != 2 || errs[0].Error() != want[0] || errs[1].Error() != want[1] {
		t.Fatalf("got %v", errs)
	}
}
