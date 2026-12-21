//ff:func feature=tangdown type=util control=sequence
//ff:what TestCaseCtxReads — every node of the case is read once, a checking cycle ends
package registry

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestCaseCtxReads(t *testing.T) {
	ctx := func(k string) []ast.DoArg { return []ast.DoArg{{Name: "v", Kind: ast.CtxArg, Value: k}} }
	f := &ast.Ref{Alias: "f", Name: "R"}
	d := &packageDoc{Path: "p/a.md", AST: &ast.Document{Cases: []ast.Case{
		{Name: "x", Nodes: []ast.Node{{Name: "a", Using: f, Args: ctx("k1")}, {Name: "b", Checking: &ast.Ref{Name: "y"}}}},
		{Name: "y", Nodes: []ast.Node{{Name: "c", Using: f, Args: ctx("k2")}, {Name: "d", Checking: &ast.Ref{Name: "x"}}}},
	}}}
	p := &tangdownPackage{Dir: "p", Docs: []*packageDoc{d}}
	seen := map[string]bool{}
	got := caseCtxReads(p, d, "x", seen)
	if len(got) != 2 || got[0].Key != "k1" || got[1].Key != "k2" {
		t.Fatalf("caseCtxReads(x) = %+v", got)
	}
	if got := caseCtxReads(p, d, "x", seen); got != nil {
		t.Fatalf("a case already seen: %+v", got)
	}
}
