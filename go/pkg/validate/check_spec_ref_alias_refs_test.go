//ff:func feature=tango type=validator control=sequence
//ff:what TestCheckSpecRefAliasRefs — an undeclared Definitions `as`/`타입` alias is TGV-010; declared, unqualified and Spec-less definitions are clean
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestCheckSpecRefAliasRefs(t *testing.T) {
	doc := &ast.Document{
		Path: "x.md",
		Sees: []ast.See{{Alias: "credit", Package: "./credit"}},
		Defs: []ast.Definition{
			{Name: "a", Kind: ast.ConstDef, Value: "650", SpecRef: &ast.Ref{Alias: "credit", Name: "Threshold"}, Line: 3},
			{Name: "b", Kind: ast.ConstDef, Value: "650", SpecRef: &ast.Ref{Name: "Threshold"}, Line: 4},
			{Name: "c", Kind: ast.ConstDef, Value: "650", Line: 5},
			{Name: "d", Kind: ast.ConstDef, Value: "650", SpecRef: &ast.Ref{Alias: "gone", Name: "Threshold"}, Line: 6},
		},
	}
	errs := checkSpecRefAliasRefs(doc)
	if len(errs) != 1 {
		t.Fatalf("errs = %v", errs)
	}
	if d := errs[0].(diag.Diagnostic); d.Code != diag.CodeUndeclaredAlias || d.Pos.Line != 6 {
		t.Fatalf("diag = %+v", d)
	}
}
