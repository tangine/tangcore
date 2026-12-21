//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what TestTerminalClaim — check that only attack paths connect nodes to one general claim
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestTerminalClaim(t *testing.T) {
	a := ast.Node{Name: "claim"}
	b := ast.Node{Name: "b", Role: ast.CounterRule}
	c := ast.Node{Name: "c", Role: ast.CounterRule}
	attack := ast.Attack{Attacker: "b", Target: "claim"}
	loop := []ast.Attack{{Attacker: "b", Target: "c"}, {Attacker: "c", Target: "b"}}
	enabled := &ast.Span{Line: 1}
	for _, tc := range []struct {
		name  string
		graph ast.Case
		valid bool
	}{
		{"empty", ast.Case{}, false},
		{"counter only", ast.Case{Nodes: []ast.Node{b}}, false},
		{"orphan exception", ast.Case{Nodes: []ast.Node{a, {Name: "x", Role: ast.ExceptRule}}}, false},
		{"two claims", ast.Case{Nodes: []ast.Node{a, {Name: "other"}}}, false},
		{"supersession alone", ast.Case{Nodes: []ast.Node{a, b}, Supersedes: []ast.Supersede{{Superseder: "claim", Superseded: "b"}}}, false},
		{"one claim", ast.Case{Nodes: []ast.Node{a, b}, Attacks: []ast.Attack{attack}}, true},
		{"cycle disabled", ast.Case{Nodes: []ast.Node{a, b, c}, Attacks: append(loop, attack)}, false},
		{"closed cycle", ast.Case{Nodes: []ast.Node{a, b, c}, Attacks: loop, AllowCycles: enabled}, false},
		{"connected cycle", ast.Case{Nodes: []ast.Node{a, b, c}, Attacks: append(loop, attack), AllowCycles: enabled}, true},
	} {
		errs := checkAttackCycle(&ast.Document{Cases: []ast.Case{tc.graph}})
		if (len(errs) == 0) != tc.valid {
			t.Errorf("%s: %v", tc.name, errs)
		}
	}
}
