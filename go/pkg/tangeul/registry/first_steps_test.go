//ff:func feature=tangdown type=util control=sequence
//ff:what TestFirstSteps — the first step writing each top-level key (conditional or not) and the first requiring each field
package registry

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestFirstSteps(t *testing.T) {
	steps := []bodyStep{
		{Require: &ast.Require{Field: "q"}},
		{Exec: &ast.Exec{Node: "c", Unless: true, Outputs: []ast.DoOutput{{Key: "w", Sub: "s", Name: "o"}}}},
		{Exec: &ast.Exec{Outputs: []ast.DoOutput{{Key: "w", Name: "o"}, {Key: "v", Name: "p"}}}},
		{Require: &ast.Require{Field: "q"}},
	}
	writes, requires := firstSteps(steps)
	if writes["w"] != 2 || writes["v"] != 3 || len(writes) != 2 || requires["q"] != 1 || len(requires) != 1 {
		t.Fatalf("writes %v, requires %v", writes, requires)
	}
}
