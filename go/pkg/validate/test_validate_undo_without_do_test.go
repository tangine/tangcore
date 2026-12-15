//ff:func feature=tango type=validator control=sequence
//ff:what TestValidateUndoWithoutDo — an undo edge with no preceding do on its node is a violation
package validate

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestValidateUndoWithoutDo verifies that `undo 'f' when 'a'` with no
// preceding `do ... when 'a'` in the same case is reported by Validate
// (spec §undo). The parsers no longer accept an undo inside a case, so the
// document is built by hand; Validate also reports the undo as a case
// execution statement.
func TestValidateUndoWithoutDo(t *testing.T) {
	doc := &ast.Document{Path: "undo_without_do.md", Package: "p", Subject: "t",
		Sees: []ast.See{{Alias: "bank", Package: "bank/core", Line: 5}},
		Cases: []ast.Case{{Name: "x", Line: 8, Nodes: []ast.Node{{Name: "a", Line: 9}},
			Execs: []ast.Exec{{Kind: ast.UndoExec, Func: &ast.Ref{Alias: "bank", Name: "f"}, Node: "a", Line: 10}}}},
	}
	err := Validate(doc)
	if err == nil {
		t.Fatal("expected undo-without-do violation, got nil")
	}
	if !strings.Contains(err.Error(), "no preceding do") {
		t.Errorf("error = %v, want mention of 'no preceding do'", err)
	}
	if !strings.Contains(err.Error(), `undo_without_do.md:10: case "x": a case only judges; undo statements are not allowed in a case`) {
		t.Errorf("error = %v, want the case-execution rejection", err)
	}
}
