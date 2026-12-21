//ff:func feature=tangdown type=validator control=sequence
//ff:what TestBodyOrderDiags — TGV-041 once per key and step at the read, a required line or a host key makes it fine
package registry

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestBodyOrderDiags(t *testing.T) {
	d := &packageDoc{Path: "p/a.md", AST: &ast.Document{}}
	p := &tangdownPackage{Dir: "p", Docs: []*packageDoc{d}}
	ctx := func(k string, col int) ast.DoArg {
		return ast.DoArg{Name: k, Kind: ast.CtxArg, Value: k, ValueSpan: ast.Span{Line: 2, Col: col, EndLine: 2, EndCol: col + 3}}
	}
	steps := []bodyStep{
		{Require: &ast.Require{Field: "q", Line: 1}},
		{Exec: &ast.Exec{Line: 2, Col: 3, Args: []ast.DoArg{ctx("w", 7), ctx("w", 20), ctx("q", 30), ctx("h", 40), ctx("u", 50)}}},
		{Exec: &ast.Exec{Line: 3, Outputs: []ast.DoOutput{{Key: "w", Name: "o"}}}},
	}
	got := bodyOrderDiags(p, d, `"e"`, steps, nil)
	if len(got) != 1 || got[0].Code != diag.CodeContextReadOrder || got[0].Pos.Line != 2 || got[0].Pos.Col != 7 ||
		got[0].Message != `step 2 of "e" reads context key "w" (a do argument) before step 3 writes it` {
		t.Fatalf("host unknown: %v", got)
	}
	got = bodyOrderDiags(p, d, `"e"`, steps, map[string]bool{"h": true})
	if len(got) != 2 || got[1].Pos.Col != 50 {
		t.Fatalf("host known: %v", got)
	}
}
