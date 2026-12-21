//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what TestRecursiveCycle — only internal rebuttal cycles can opt in
package validate

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"testing"
)

func TestRecursiveCycle(t *testing.T) {
	edge := func(a, b string) ast.Attack { return ast.Attack{Attacker: a, Target: b} }
	for _, tc := range []struct {
		name          string
		extra         []ast.Attack
		exception, ok bool
	}{
		{"no exit", nil, false, false},
		{"exit", []ast.Attack{edge("c", "a")}, false, true},
		{"overlap", []ast.Attack{edge("b", "c"), edge("d", "b"), edge("b", "a")}, false, true},
		{"exception in cycle", []ast.Attack{edge("c", "a")}, true, false},
		{"claim in cycle", []ast.Attack{edge("c", "a"), edge("a", "b")}, false, false},
	} {
		c := ast.Case{Name: "move", AllowCycles: &ast.Span{Line: 2}, Nodes: []ast.Node{{Name: "a"}, {Name: "b", Role: ast.CounterRule}, {Name: "c", Role: ast.CounterRule}, {Name: "d", Role: ast.CounterRule}}, Attacks: append([]ast.Attack{edge("b", "d"), edge("d", "c"), edge("c", "b")}, tc.extra...)}
		if tc.exception {
			c.Nodes[3].Role = ast.ExceptRule
		}
		d := &ast.Document{Cases: []ast.Case{c}}
		if errs := checkAttackCycle(d); (len(errs) == 0) != tc.ok {
			t.Fatalf("%s: %v", tc.name, errs)
		}
		d.Cases[0].AllowCycles = nil
		if len(checkAttackCycle(d)) == 0 {
			t.Fatal("default accepted cycle")
		}
	}
}
