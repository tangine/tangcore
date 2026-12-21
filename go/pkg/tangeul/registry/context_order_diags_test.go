//ff:func feature=tangdown type=validator control=sequence
//ff:what TestContextOrderDiags — every endpoint and internal body is checked, host keys from the options
package registry

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestContextOrderDiags(t *testing.T) {
	read := func(k string) []ast.DoArg { return []ast.DoArg{{Name: "a", Kind: ast.CtxArg, Value: k}} }
	d := &packageDoc{Path: "p/a.md", AST: &ast.Document{
		Provides: []ast.Endpoint{{Name: "e", Execs: []ast.Exec{
			{Line: 2, Args: read("w")},
			{Line: 3, Outputs: []ast.DoOutput{{Key: "w", Name: "o"}}},
			{Line: 4, Args: read("h")},
		}}},
		Internals: []ast.Internal{{Kind: ast.EveryTick, Interval: "30s", Execs: []ast.Exec{
			{Line: 7, Args: read("t")},
			{Line: 8, Outputs: []ast.DoOutput{{Key: "t", Name: "o"}}},
		}}},
	}}
	p := &tangdownPackage{Dir: "p", Docs: []*packageDoc{d}}
	got := contextOrderDiags(p, PackageOptions{})
	if len(got) != 2 || !strings.Contains(got[0].Message, `of "e"`) || !strings.Contains(got[1].Message, "of internal every 30s") {
		t.Fatalf("host unknown: %v", got)
	}
	if got := contextOrderDiags(p, PackageOptions{HostKeys: []string{}}); len(got) != 3 || got[1].Pos.Line != 4 {
		t.Fatalf("no host keys: %v", got)
	}
	if got := contextOrderDiags(p, PackageOptions{HostKeys: []string{"h"}}); len(got) != 2 {
		t.Fatalf("host key h: %v", got)
	}
}

func TestPhaseContextOrder(t *testing.T) {
	sense := ast.Exec{Line: 3, Outputs: []ast.DoOutput{{Key: "distance", Name: "value"}}}
	act := ast.Exec{Line: 8, Args: []ast.DoArg{{Name: "value", Kind: ast.CtxArg, Value: "distance"}}, Outputs: []ast.DoOutput{{Key: "receipt", Name: "id"}}}
	sys := ast.System{Name: "move", Observations: []ast.Exec{sense}, Actions: []ast.Exec{act}}
	ep := ast.Endpoint{Name: "start", Execs: []ast.Exec{{Line: 10, System: "move"}, {Line: 11, Args: []ast.DoArg{{Name: "id", Kind: ast.CtxArg, Value: "receipt"}}}}}
	d := &packageDoc{Path: "p/a.md", AST: &ast.Document{Systems: []ast.System{sys}, Provides: []ast.Endpoint{ep}}}
	p := &tangdownPackage{Dir: "p", Docs: []*packageDoc{d}}
	opts := PackageOptions{HostKeys: []string{}}
	if ds := contextOrderDiags(p, opts); len(ds) != 0 {
		t.Fatal(ds)
	}
	sys.Observations[0].Args = ep.Execs[1].Args
	if ds := contextOrderDiags(p, opts); len(ds) != 1 || ds[0].Pos.Line != 3 {
		t.Fatal(ds)
	}
}
