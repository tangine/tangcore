//ff:func feature=tango type=validator control=sequence
//ff:what TestContextOrderDiags — every endpoint and internal body is checked, host keys from the options
package registry

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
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
	p := &tangoPackage{Dir: "p", Docs: []*packageDoc{d}}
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
