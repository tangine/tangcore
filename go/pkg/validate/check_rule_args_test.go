//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what TestCheckRuleArgs — rule arguments of nodes and Rules entries get the do-argument value checks; checking nodes take none
package validate

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestCheckRuleArgs checks checkRuleArgs: rule arguments on a host-function
// node (aliased or local) and on a host-function Rules entry pass; the value
// checks report with the `case "x" node "n"` / `rule "n"` owner and the entry
// path; a checking node with arguments is rejected.
func TestCheckRuleArgs(t *testing.T) {
	ok := []ast.DoArg{{Name: "password", Kind: ast.CtxArg, Value: "request", Sub: "password"}}
	deep := []ast.DoArg{{Name: "o", Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "p", Kind: ast.ObjectArg}}}}
	doc := &ast.Document{
		Path: "r.md",
		Rules: []ast.InlineRule{
			{Name: "host", Line: 1, Using: &ast.Ref{Alias: "auth", Name: "VerifyPassword"}, Args: ok},
			{Name: "bad", Line: 3, Using: &ast.Ref{Name: "f"}, Args: []ast.DoArg{{Name: "a", Kind: ast.CtxArg}}},
		},
		Cases: []ast.Case{{Name: "c", Nodes: []ast.Node{
			{Name: "aliased", Line: 10, Using: &ast.Ref{Alias: "auth", Name: "F"}, Args: ok},
			{Name: "local", Line: 11, Args: ok},
			{Name: "chk", Line: 12, Checking: &ast.Ref{Name: "d"}, Args: ok},
			{Name: "deep", Line: 13, Args: deep},
		}}},
	}
	want := []string{
		`r.md:12: case "c" node "chk": a checking node takes no rule arguments; only a rule with a host function does`,
		`r.md:13: case "c" node "deep": rule argument "o.p" nests an object too deeply`,
		`r.md:3: rule "bad": rule argument "a" has an empty ctx key`,
	}
	errs := checkRuleArgs(doc)
	if len(errs) != len(want) {
		t.Fatalf("errs = %v, want %d", errs, len(want))
	}
	for i, w := range want {
		if !strings.HasPrefix(errs[i].Error(), w) {
			t.Errorf("errs[%d] = %v, want prefix %q", i, errs[i], w)
		}
	}
}
