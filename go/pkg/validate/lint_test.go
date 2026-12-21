//ff:func feature=tangdown type=validator control=sequence
//ff:what TestLintTimeOfDay — unguarded tick do, then the time-of-day schedule warning, in order
package validate

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestLintTimeOfDay(t *testing.T) {
	doc := &ast.Document{
		Path:      "x.geul",
		Cases:     []ast.Case{{Name: "c", Nodes: []ast.Node{{Name: "a"}}}},
		Internals: []ast.Internal{{Kind: ast.EveryTick, Interval: "7:00", Execs: []ast.Exec{{Kind: ast.DoExec, Node: "c", Func: &ast.Ref{Name: "act"}}}}},
	}
	got := Lint(doc)
	if len(got) != 2 || !strings.Contains(got[0], "no once guard") || !strings.Contains(got[1], "time-of-day schedule is not supported by gen") {
		t.Fatalf("got %q", got)
	}
	if got := Lint(&ast.Document{}); len(got) != 0 {
		t.Fatalf("empty: %q", got)
	}
}
