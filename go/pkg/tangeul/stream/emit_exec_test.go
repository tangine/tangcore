//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestEmitExecStmt — undeclared trigger/kind/certainty/func/case errors and do/undo/run success paths
package stream

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// TestEmitExecStmt drives every emitExecStmt branch: an undeclared `when`
// trigger, an unrecognized ExecKind (codebook.ExecPropCode failure), an invalid
// Certainty op (execFlags failure), a do/undo exec with a nil Func, a do/undo
// exec whose Func references an undeclared alias (emitFuncRef failure), a do
// exec carrying ctx-key arguments (no TOULMIN slot to encode them), a
// do/undo success, a run exec to an undeclared case, and a run success. The
// final `if err := appendEdge(...)` guard is not exercised: PropDo/PropUndo
// always carry a non-nil DstFunc here and PropRun always carries a resolved
// DstTID, with Gate kept in sync with EdgeFlagGate by execFlags, so
// tangine.EncodeEdge cannot fail for any shape this function builds.
func TestEmitExecStmt(t *testing.T) {
	e := testEnc(&tidTable{
		nodeByCase:  map[string]tangine.TID{nodeKey(0, "trig"): 5},
		caseByName:  map[string]tangine.TID{"declared-case": 9},
		aliasByName: map[string]tangine.TID{},
	})
	span := tangine.Span{Off: 0, Len: 1}
	ref := doc.StmtRef{Sec: 5, Path: []int{0, 3, 0}}

	cases := []struct {
		name    string
		x       ast.Exec
		wantErr bool
	}{
		{"undeclared trigger", ast.Exec{Node: "missing", Kind: ast.DoExec, Func: &ast.Ref{Name: "f"}}, true},
		{"unknown exec kind", ast.Exec{Node: "trig", Kind: ast.ExecKind(99)}, true},
		{"invalid certainty op", ast.Exec{Node: "trig", Kind: ast.DoExec, Func: &ast.Ref{Name: "f"}, Certainty: &ast.Certainty{Op: "weird", Percent: 50}}, true},
		{"do missing func", ast.Exec{Node: "trig", Kind: ast.DoExec, Func: nil}, true},
		{"do undeclared alias", ast.Exec{Node: "trig", Kind: ast.DoExec, Func: &ast.Ref{Alias: "bad", Name: "f"}}, true},
		{"do success", ast.Exec{Node: "trig", Kind: ast.DoExec, Func: &ast.Ref{Name: "f"}, Once: true, Certainty: &ast.Certainty{Op: "at least", Percent: 75}}, false},
		{"undo success", ast.Exec{Node: "trig", Kind: ast.UndoExec, Func: &ast.Ref{Name: "g"}}, false},
		{"run undeclared case", ast.Exec{Node: "trig", Kind: ast.RunExec, Case: "missing-case"}, true},
		{"run success", ast.Exec{Node: "trig", Kind: ast.RunExec, Case: "declared-case"}, false},
		{"do with arguments", ast.Exec{Node: "trig", Kind: ast.DoExec, Func: &ast.Ref{Name: "f"}, Args: []ast.DoArg{{Name: "list", Kind: ast.CtxArg, Value: "list"}}}, true},
		{"do with output", ast.Exec{Node: "trig", Kind: ast.DoExec, Func: &ast.Ref{Name: "f"}, Outputs: []ast.DoOutput{{Key: "total", Name: "total"}}}, true},
	}
	for _, c := range cases {
		got, err := emitExecStmt(e, ref, c.x, span)
		if c.wantErr && err == nil {
			t.Errorf("%s: expected error, got nil", c.name)
		}
		if c.wantErr {
			continue
		}
		if err != nil {
			t.Fatalf("%s: emitExecStmt: %v", c.name, err)
		}
		if len(got) == 0 {
			t.Errorf("%s: expected non-empty words", c.name)
		}
	}
}
