//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what TestNestingGraph — too deep containers violate, except an array element object at depth 3 (not what is inside it)
package validate

import (
	"testing"

	"github.com/toulminhq/tango/go/pkg/ast"
)

func TestNestingGraph(t *testing.T) {
	cases := []struct {
		f    nestingFact
		want bool
	}{
		{nestingFact{2, ast.ObjectArg, ast.ArrayArg}, false},
		{nestingFact{3, ast.ArrayArg, ast.ObjectArg}, false},
		{nestingFact{3, ast.ArrayArg, ast.ArrayArg}, true},
		{nestingFact{3, ast.ObjectArg, ast.ObjectArg}, true},
		{nestingFact{4, ast.ObjectArg, ast.ObjectArg}, true},
		{nestingFact{4, ast.ArrayArg, ast.ObjectArg}, true},
	}
	for _, c := range cases {
		if got := violates(nestingGraph(), c.f); got != c.want {
			t.Errorf("violates(%+v) = %v, want %v", c.f, got, c.want)
		}
	}
}
