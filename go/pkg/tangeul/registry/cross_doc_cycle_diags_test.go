//ff:func feature=tango type=validator control=sequence
//ff:what TestCrossDocCycleDiags — a cycle across packages touching the checked one is reported, a one-document cycle is not
package registry

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestCrossDocCycleDiags(t *testing.T) {
	root := &tangoPackage{Dir: "app", Abs: "/x/app"}
	lib := &tangoPackage{Dir: "lib", Abs: "/x/lib"}
	a := &packageDoc{Path: "app/a.md", Tango: map[string]*tangoPackage{"lib": lib}, AST: &ast.Document{Cases: []ast.Case{
		{Name: "ca", Line: 4, Nodes: []ast.Node{{Checking: &ast.Ref{Alias: "lib", Name: "cb"}}}},
		{Name: "self1", Line: 8, Nodes: []ast.Node{{Checking: &ast.Ref{Name: "self2"}}}},
		{Name: "self2", Line: 9, Nodes: []ast.Node{{Checking: &ast.Ref{Name: "self1"}}}},
	}}}
	b := &packageDoc{Path: "lib/b.md", Tango: map[string]*tangoPackage{"app": root}, AST: &ast.Document{Cases: []ast.Case{
		{Name: "cb", Line: 2, Nodes: []ast.Node{{Checking: &ast.Ref{Alias: "app", Name: "ca"}}}},
	}}}
	root.Docs = []*packageDoc{a}
	lib.Docs = []*packageDoc{b}
	l := &packageLoader{pkgs: map[string]*tangoPackage{root.Abs: root, lib.Abs: lib}}
	out := crossDocCycleDiags(l, root)
	if len(out) != 1 || out[0].Pos.Line != 4 || !strings.Contains(out[0].Message, "app/a.md#ca") {
		t.Fatalf("diags = %v", out)
	}
}
