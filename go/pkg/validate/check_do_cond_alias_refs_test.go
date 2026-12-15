//ff:func feature=tango type=validator control=sequence
//ff:what TestCheckDoCondAliasRefs — an undeclared do-condition alias is TGV-010; declared, unqualified and unconditional dos are clean
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestCheckDoCondAliasRefs(t *testing.T) {
	f := &ast.Ref{Name: "f"}
	doc := &ast.Document{
		Path: "x.md",
		Sees: []ast.See{{Alias: "adm", Package: "./adm"}},
		Provides: []ast.Endpoint{{Name: "e", Execs: []ast.Exec{
			{Kind: ast.DoExec, Func: f, Node: "c", NodeAlias: "adm", Line: 3},
			{Kind: ast.DoExec, Func: f, Node: "c", Line: 4},
			{Kind: ast.DoExec, Func: f, Line: 5},
		}}},
		Internals: []ast.Internal{{Kind: ast.OnEvent, Event: "ev", Line: 6, Execs: []ast.Exec{
			{Kind: ast.DoExec, Func: f, Node: "c", NodeAlias: "gone", Line: 7},
		}}},
	}
	errs := checkDoCondAliasRefs(doc)
	if len(errs) != 1 {
		t.Fatalf("errs = %v", errs)
	}
	if d := errs[0].(diag.Diagnostic); d.Code != diag.CodeUndeclaredAlias || d.Pos.Line != 7 {
		t.Fatalf("diag = %+v", d)
	}
}
