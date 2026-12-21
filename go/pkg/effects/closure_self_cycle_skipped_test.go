//ff:func feature=tangdown type=analyzer control=sequence
//ff:what TestClosureSelfCycleSkipped — a legacy case that runs itself is not walked; the endpoint's own do is listed
package effects

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestClosureSelfCycleSkipped keeps the previous self-cycle fixture (a case
// that runs itself) next to one endpoint do statement: Closure follows no
// case edge, so it terminates and lists only the endpoint's do.
func TestClosureSelfCycleSkipped(t *testing.T) {
	ref := &ast.Ref{Name: "f"}
	doc := &ast.Document{
		Cases: []ast.Case{{Name: "cyclic", Execs: []ast.Exec{
			{Kind: ast.RunExec, Case: "cyclic", Node: "n1"},
			{Kind: ast.DoExec, Func: ref, Node: "n1"},
		}}},
		Provides: []ast.Endpoint{{Name: "start", Runs: []string{"cyclic"}, Execs: []ast.Exec{
			{Kind: ast.DoExec, Func: &ast.Ref{Name: "g"}, Node: "cyclic"},
		}}},
	}
	entries, err := Closure(doc, "start")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []Entry{{Owner: `provides "start"`, Func: ast.Ref{Name: "g"}, Case: "cyclic"}}
	if !reflect.DeepEqual(entries, want) {
		t.Fatalf("Closure(start) = %+v, want %+v", entries, want)
	}
}
