//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what TestBindingGraph — predicate properties on a node violate only when a same-name rule is declared; role/weight/level never do
package validate

import (
	"testing"

	"github.com/toulminhq/tango/go/pkg/ast"
)

func TestBindingGraph(t *testing.T) {
	q := 0.5
	cases := []struct {
		f    bindingFact
		want bool
	}{
		{bindingFact{ast.Node{Using: &ast.Ref{Name: "f"}}, true}, true},
		{bindingFact{ast.Node{With: []string{"w"}}, true}, true},
		{bindingFact{ast.Node{Args: []ast.DoArg{{Name: "a"}}}, true}, true},
		{bindingFact{ast.Node{Grounds: []string{"g"}}, true}, true},
		{bindingFact{ast.Node{Using: &ast.Ref{Name: "f"}}, false}, false},
		{bindingFact{ast.Node{Role: ast.CounterRule, Qualified: &q, Level: ast.LevelFail}, true}, false},
	}
	for i, c := range cases {
		if got := violates(bindingGraph(), c.f); got != c.want {
			t.Errorf("case %d: violates = %v, want %v", i, got, c.want)
		}
	}
}
