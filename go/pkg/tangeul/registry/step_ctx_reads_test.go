//ff:func feature=tangdown type=util control=sequence
//ff:what TestStepCtxReads — a do reads its arguments, and its condition case's reads only where the case is first judged
package registry

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestStepCtxReads(t *testing.T) {
	d := &packageDoc{Path: "p/a.md", AST: &ast.Document{Cases: []ast.Case{
		{Name: "x", Nodes: []ast.Node{{Name: "a", Using: &ast.Ref{Alias: "f", Name: "R"}, Args: []ast.DoArg{{Name: "v", Kind: ast.CtxArg, Value: "k"}}}}},
	}}}
	p := &tangdownPackage{Dir: "p", Docs: []*packageDoc{d}}
	cond := ast.Span{Line: 9, Col: 6}
	e := &ast.Exec{Node: "x", CondSpan: cond, Args: []ast.DoArg{{Name: "a", Kind: ast.CtxArg, Value: "arg"}}}
	judged := map[string]bool{}
	got := stepCtxReads(p, d, e, judged)
	if len(got) != 2 || got[0].Key != "arg" || got[0].Via != "a do argument" || got[1].Key != "k" || got[1].At != cond || got[1].Via != `rule "a" of case "x", judged here` {
		t.Fatalf("first judgment: %+v", got)
	}
	if got := stepCtxReads(p, d, e, judged); len(got) != 1 || got[0].Key != "arg" {
		t.Fatalf("judged already: %+v", got)
	}
	if got := stepCtxReads(p, d, &ast.Exec{Node: "none"}, judged); got != nil {
		t.Fatalf("a missing case: %+v", got)
	}
}
