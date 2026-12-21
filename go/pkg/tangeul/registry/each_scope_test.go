//ff:func feature=tangdown type=validator control=sequence
//ff:what TestEachScope — validate the list key and exclude local bindings and loop outputs from parent reads
package registry

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestEachScope(t *testing.T) {
	d := &packageDoc{Path: "p/r.md", AST: &ast.Document{}}
	pkg := &tangdownPackage{Dir: "p", Docs: []*packageDoc{d}}
	loops := []ast.Iteration{{Mode: "each", List: "rows", Item: "row", Line: 1}}
	read := func(k string) []ast.DoArg { return []ast.DoArg{{Name: "value", Kind: ast.CtxArg, Value: k}} }
	steps := []bodyStep{
		{Exec: &ast.Exec{Each: loops, Line: 2, Args: read("row"), Outputs: []ast.DoOutput{{Key: "local", Name: "v"}}}},
		{Exec: &ast.Exec{Each: loops, Line: 3, Args: read("local")}},
		{Exec: &ast.Exec{Line: 4, Args: read("local")}},
	}
	got := bodyOrderDiags(pkg, d, "inspect", steps, map[string]bool{"rows": true})
	if len(got) != 1 || got[0].Pos.Line != 4 || !strings.Contains(got[0].Message, "local") {
		t.Fatal(got)
	}
	got = bodyOrderDiags(pkg, d, "inspect", steps[:1], map[string]bool{})
	if len(got) != 1 || !strings.Contains(got[0].Message, "rows") {
		t.Fatal(got)
	}
}
