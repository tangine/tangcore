//ff:func feature=tangdown type=validator control=sequence
//ff:what TestDiagnose — Diagnose returns the Validate errors (TGV) then the Lint warnings (TGL); Validate and Lint agree with it
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestDiagnose(t *testing.T) {
	doc := &ast.Document{Path: "d.md", Package: "p", Subject: "d",
		Cases:     []ast.Case{{Name: "c", Line: 2, Nodes: []ast.Node{{Name: "ok"}}}, {Name: "c", Line: 3, Nodes: []ast.Node{{Name: "ok"}}}},
		Internals: []ast.Internal{{Kind: ast.EveryTick, Interval: "7:00", Line: 5}},
	}
	l := Diagnose(doc)
	if len(l) != 2 {
		t.Fatalf("Diagnose = %v", l)
	}
	if l[0].Code != diag.CodeDuplicateName || l[0].Level != diagnostic.LevelCheck || l[0].Pos.Line != 3 {
		t.Errorf("first = %#v", l[0])
	}
	if l[1].Code != diag.CodeClockSchedule || l[1].Level != diagnostic.LevelLint || l[1].Pos.Line != 5 {
		t.Errorf("second = %#v", l[1])
	}
	if err := Validate(doc); err == nil || err.Error() != l.Filter(diagnostic.LevelCheck).Error() {
		t.Errorf("Validate = %v", err)
	}
	if w := Lint(doc); len(w) != 1 || w[0] != l[1:2].Error() {
		t.Errorf("Lint = %v", w)
	}
}
