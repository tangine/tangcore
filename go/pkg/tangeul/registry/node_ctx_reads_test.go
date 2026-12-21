//ff:func feature=tangdown type=util control=sequence
//ff:what TestNodeCtxReads — a node reads its own arguments, its rule declaration's when it names no function, or the checked case's
package registry

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestNodeCtxReads(t *testing.T) {
	ctx := func(k string) []ast.DoArg { return []ast.DoArg{{Name: "v", Kind: ast.CtxArg, Value: k}} }
	d := &packageDoc{Path: "p/a.md", AST: &ast.Document{
		Rules: []ast.InlineRule{{Name: "r", Using: &ast.Ref{Alias: "f", Name: "R"}, Args: ctx("decl")}},
		Cases: []ast.Case{{Name: "y", Nodes: []ast.Node{{Name: "r"}}}},
	}}
	p := &tangdownPackage{Dir: "p", Docs: []*packageDoc{d}}
	got := nodeCtxReads(p, d, "x", ast.Node{Name: "r", Args: ctx("own")}, map[string]bool{})
	if len(got) != 2 || got[0].Key != "own" || got[1].Key != "decl" || got[0].Via != `rule "r" of case "x"` {
		t.Errorf("declared rule: %+v", got)
	}
	got = nodeCtxReads(p, d, "x", ast.Node{Name: "r", Using: &ast.Ref{Alias: "f", Name: "R"}, Args: ctx("own")}, map[string]bool{})
	if len(got) != 1 || got[0].Key != "own" {
		t.Errorf("own function: %+v", got)
	}
	got = nodeCtxReads(p, d, "x", ast.Node{Name: "k", Checking: &ast.Ref{Name: "y"}}, map[string]bool{})
	if len(got) != 1 || got[0].Key != "decl" || got[0].Via != `rule "r" of case "y"` {
		t.Errorf("checking: %+v", got)
	}
	if got := nodeCtxReads(p, d, "x", ast.Node{Name: "k", Checking: &ast.Ref{Name: "none"}}, map[string]bool{}); got != nil {
		t.Errorf("checking a missing case: %+v", got)
	}
}
