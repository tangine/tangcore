//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what TestCheckRuleBindings — rules need a host function; bound nodes may not check or repeat rule properties (rule arguments included)
package validate

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestCheckRuleBindings(t *testing.T) {
	doc := &ast.Document{
		Path: "p.md",
		Rules: []ast.InlineRule{
			{Name: "expr", Line: 1, Using: &ast.Ref{Alias: "check", Name: "F"}},
			{Name: "host", Line: 2, Using: &ast.Ref{Name: "f"}},
			{Name: "neither", Line: 3},
		},
		Cases: []ast.Case{{Name: "c", Nodes: []ast.Node{
			{Name: "expr", Line: 10},
			{Name: "free", Line: 11, Using: &ast.Ref{Name: "g"}, With: []string{"w"}},
			{Name: "host", Line: 12, Checking: &ast.Ref{Name: "other"}},
			{Name: "expr", Line: 13, With: []string{"w"}},
			{Name: "host", Line: 14, Grounds: []string{"g"}},
			{Name: "expr", Line: 15, Using: &ast.Ref{Name: "h"}},
			{Name: "host", Line: 16, Args: []ast.DoArg{{Name: "a", Kind: ast.NumberArg, Value: "1"}}},
		}}},
	}
	errs := checkRuleBindings(doc)
	want := []string{
		`p.md:3: rule "neither" must declare a host function`,
		`p.md:12: case "c": checking node "host" conflicts with a rule declaration`,
		`p.md:13: case "c": node "expr" repeats predicate properties`,
		`p.md:14: case "c": node "host" repeats predicate properties`,
		`p.md:15: case "c": node "expr" repeats predicate properties`,
		`p.md:16: case "c": node "host" repeats predicate properties`,
	}
	if len(errs) != len(want) {
		t.Fatalf("errs = %v, want %d", errs, len(want))
	}
	for i, w := range want {
		if !strings.HasPrefix(errs[i].Error(), w) {
			t.Errorf("errs[%d] = %v, want prefix %q", i, errs[i], w)
		}
	}
}
