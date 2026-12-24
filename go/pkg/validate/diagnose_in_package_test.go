//ff:func feature=tangdown type=validator control=sequence
//ff:what TestDiagnoseInPackage — sibling cases resolve, alias kinds are checked, and a single-document Diagnose is unchanged
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestDiagnoseInPackage(t *testing.T) {
	doc := &ast.Document{Path: "a.md", Package: "p", Subject: "a",
		Sees: []ast.See{{Alias: "adm", Package: "admin", Line: 2}},
		Cases: []ast.Case{{Name: "c", Line: 5, Attacks: []ast.Attack{{Attacker: "m", Target: "n"}}, Nodes: []ast.Node{
			{Name: "n", Checking: &ast.Ref{Name: "sibling"}, Line: 6},
			{Name: "m", Checking: &ast.Ref{Alias: "adm", Name: "ok"}, Line: 7},
		}}},
		Provides: []ast.Endpoint{{Name: "e", Line: 9, Execs: []ast.Exec{{Kind: ast.DoExec, Func: &ast.Ref{Name: "f"}, Node: "sibling", Line: 10}}}},
	}
	single := Diagnose(doc).Filter(diagnostic.LevelCheck)
	if len(single) != 2 || single[0].Code != diag.CodeMissingCase || single[1].Code != diag.CodeMissingCase {
		t.Fatalf("single document must not know the sibling case: %v", single)
	}
	got := DiagnoseInPackage(doc, map[string]bool{"sibling": true}, map[string]map[string]bool{"adm": {"ok": true}}).Filter(diagnostic.LevelCheck)
	if len(got) != 0 {
		t.Fatalf("package check: %v", got)
	}
	got = DiagnoseInPackage(doc, map[string]bool{"sibling": true}, map[string]map[string]bool{"adm": {}}).Filter(diagnostic.LevelCheck)
	if len(got) != 1 || got[0].Code != diag.CodeMissingCase || got[0].Pos.Line != 7 {
		t.Fatalf("missing case in the referenced package: %v", got)
	}
}
