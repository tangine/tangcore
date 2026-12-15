//ff:func feature=tango type=codegen control=sequence
//ff:what TestNodeFnAliasAndRule — alias checking targets the sibling Checking rule func (keyword alias renamed); bound host rules supply the function (registered directly)
package gen

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestNodeFnAliasAndRule(t *testing.T) {
	gc := &genContext{Doc: &ast.Document{}, Rules: map[string]ast.InlineRule{
		"tries exhausted": {Name: "tries exhausted", Using: &ast.Ref{Alias: "ratchet", Name: "triesExhausted"}},
		"bare":            {Name: "bare"},
	}}
	if got := nodeFn(gc, ast.Node{Name: "n", Checking: &ast.Ref{Alias: "gate", Name: "can pass"}}); got != "gate.CheckingCanPass" {
		t.Fatalf("alias checking = %q", got)
	}
	if got := nodeFn(gc, ast.Node{Name: "n", Checking: &ast.Ref{Alias: "error", Name: "can pass"}}); got != "errorpkg.CheckingCanPass" {
		t.Fatalf("keyword alias checking = %q", got)
	}
	if got := nodeFn(gc, ast.Node{Name: "tries exhausted"}); got != "ratchet.TriesExhausted" {
		t.Fatalf("bound host rule = %q", got)
	}
	if got := nodeFn(gc, ast.Node{Name: "bare"}); got != "bare" {
		t.Fatalf("rule without host function = %q", got)
	}
}
