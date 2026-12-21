//ff:func feature=tangdown type=validator control=sequence
//ff:what TestCheckingAliasKindErrs — collects the checking-target violations of every case node in order
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestCheckingAliasKindErrs(t *testing.T) {
	doc := &ast.Document{Path: "a.md",
		Sees: []ast.See{{Alias: "t", Package: "t"}},
		Cases: []ast.Case{{Name: "c", Nodes: []ast.Node{
			{Name: "ok", Checking: &ast.Ref{Alias: "t", Name: "x"}, Line: 2},
			{Name: "bad", Checking: &ast.Ref{Alias: "t", Name: "y"}, Line: 3},
		}}},
	}
	errs := checkingAliasKindErrs(doc, map[string]map[string]bool{"t": {"x": true}})
	if len(errs) != 1 || errs[0].Error() != `a.md:3: case "c": node "bad" checking target case "y" does not exist in TANGDOWN package "t"` {
		t.Fatalf("got %v", errs)
	}
}
