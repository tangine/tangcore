//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what TestOrderBodySteps — requires and do statements merge by line, requires first on ties, do indices kept
package gen

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestOrderBodySteps(t *testing.T) {
	reqs := []ast.Require{{Field: "a", Line: 2}, {Field: "b", Line: 5}}
	execs := []ast.Exec{{Node: "x", Line: 3}, {Node: "y", Line: 5}, {Node: "z", Line: 6}}
	steps := orderBodySteps(reqs, execs)
	want := []string{"req a", "do x 0", "req b", "do y 1", "do z 2"}
	if len(steps) != len(want) {
		t.Fatalf("got %d steps, want %d", len(steps), len(want))
	}
	for i, s := range steps {
		got := ""
		if s.Require != nil {
			got = "req " + s.Require.Field
		} else {
			got = "do " + s.Exec.Node + " " + string(rune('0'+s.DoIdx))
		}
		if got != want[i] {
			t.Errorf("step %d = %q, want %q", i, got, want[i])
		}
	}
	if len(orderBodySteps(nil, nil)) != 0 {
		t.Error("empty body should have no steps")
	}
}
