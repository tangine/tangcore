//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what TestLintDiagnostics — the TGL warnings come in rule order: unguarded do, certainty gate, clock schedule
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestLintDiagnostics(t *testing.T) {
	doc := &ast.Document{Path: "l.md", Internals: []ast.Internal{
		{Kind: ast.EveryTick, Interval: "7:00", Line: 1, Execs: []ast.Exec{
			{Kind: ast.DoExec, Func: &ast.Ref{Name: "f"}, Node: "c", Certainty: &ast.Certainty{Op: "at most", Percent: 40}, Line: 2},
		}},
	}}
	l := lintDiagnostics(doc)
	want := []string{diag.CodeUnguardedInternalDo, diag.CodeGateNeverPasses, diag.CodeClockSchedule}
	if len(l) != len(want) {
		t.Fatalf("lintDiagnostics = %v", l)
	}
	for i, c := range want {
		if l[i].Code != c || l[i].Level != diagnostic.LevelLint {
			t.Errorf("warning %d = %#v, want %s", i, l[i], c)
		}
	}
	if l := lintDiagnostics(&ast.Document{}); len(l) != 0 {
		t.Fatalf("empty document: %v", l)
	}
}
