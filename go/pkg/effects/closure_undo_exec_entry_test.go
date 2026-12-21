//ff:func feature=tangdown type=analyzer control=sequence
//ff:what TestClosureUndoExecEntry — a legacy undo/run statement in a provides body yields no entry
package effects

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestClosureUndoExecEntry checks that an undo or run statement in a provides
// body (only a legacy AST carries one; Validate rejects it) has no effect
// entry, while the do statement around it keeps its place.
func TestClosureUndoExecEntry(t *testing.T) {
	doc := &ast.Document{
		Provides: []ast.Endpoint{{Name: "start", Execs: []ast.Exec{
			{Kind: ast.UndoExec, Func: &ast.Ref{Name: "f"}, Node: "c"},
			{Kind: ast.DoExec, Func: &ast.Ref{Name: "g"}, Once: true},
			{Kind: ast.RunExec, Case: "c", Node: "c"},
		}}},
	}
	entries, err := Closure(doc, "start")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []Entry{{Owner: `provides "start"`, Func: ast.Ref{Name: "g"}, Once: true}}
	if !reflect.DeepEqual(entries, want) {
		t.Fatalf("Closure(start) = %+v, want %+v", entries, want)
	}
}
