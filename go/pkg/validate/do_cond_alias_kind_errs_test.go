//ff:func feature=tango type=validator control=sequence
//ff:what TestDoCondAliasKindErrs — body do conditions are judged in document order; the package check reports them through checkAliasKinds
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestDoCondAliasKindErrs(t *testing.T) {
	f := &ast.Ref{Name: "f"}
	doc := &ast.Document{
		Path: "x.md",
		Sees: []ast.See{{Alias: "adm", Package: "./adm"}},
		Provides: []ast.Endpoint{{Name: "e", Execs: []ast.Exec{
			{Kind: ast.DoExec, Func: f, Node: "ok", NodeAlias: "adm", Line: 3},
			{Kind: ast.DoExec, Func: f, Node: "nope", NodeAlias: "adm", Line: 4},
		}}},
	}
	tangoCases := map[string]map[string]bool{"adm": {"ok": true}}
	if errs := doCondAliasKindErrs(doc, tangoCases); len(errs) != 1 {
		t.Fatalf("errs = %v", errs)
	}
	if errs := checkAliasKinds(doc, tangoCases); len(errs) != 1 {
		t.Fatalf("checkAliasKinds errs = %v", errs)
	}
}
