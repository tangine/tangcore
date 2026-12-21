//ff:func feature=tangdown type=util control=sequence
//ff:what TestCheckingGraphAddDoc — every case becomes a vertex, only resolvable checking nodes become edges
package registry

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestCheckingGraphAddDoc(t *testing.T) {
	d := &packageDoc{Path: "app/a.md", AST: &ast.Document{Cases: []ast.Case{
		{Name: "one", Line: 3, Nodes: []ast.Node{
			{Name: "n1", Checking: &ast.Ref{Name: "two"}},
			{Name: "n2"},
		}},
		{Name: "two", Line: 7},
	}}}
	p := &tangdownPackage{Dir: "app", Abs: "/x/app", Docs: []*packageDoc{d}}
	g := &checkingGraph{Edges: make(map[string][]string), Vertices: make(map[string]caseVertex)}
	g.addDoc(p, d, true)
	want := map[string][]string{"/x/app/a.md#one": {"/x/app/a.md#two"}}
	if !reflect.DeepEqual(g.Edges, want) {
		t.Fatalf("edges = %v, want %v", g.Edges, want)
	}
	v := g.Vertices["/x/app/a.md#two"]
	if len(g.Vertices) != 2 || v.Label != "app/a.md#two" || v.At.Line != 7 || v.Doc != d || !v.Root {
		t.Fatalf("vertices = %+v", g.Vertices)
	}
}
