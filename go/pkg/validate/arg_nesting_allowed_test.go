//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what TestArgNestingAllowed — objects/arrays at depth 2, only an array's object at depth 3, nothing deeper
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestArgNestingAllowed checks every depth/parent/kind combination that
// argNestingAllowed decides.
func TestArgNestingAllowed(t *testing.T) {
	cases := []struct {
		depth        int
		parent, kind ast.DoArgKind
		want         bool
	}{
		{2, ast.ObjectArg, ast.ObjectArg, true},
		{2, ast.ObjectArg, ast.ArrayArg, true},
		{3, ast.ArrayArg, ast.ObjectArg, true},
		{3, ast.ArrayArg, ast.ArrayArg, false},
		{3, ast.ObjectArg, ast.ObjectArg, false},
		{3, ast.ObjectArg, ast.ArrayArg, false},
		{4, ast.ArrayArg, ast.ObjectArg, false},
	}
	for _, c := range cases {
		if got := argNestingAllowed(c.depth, c.parent, c.kind); got != c.want {
			t.Errorf("argNestingAllowed(%d, %s, %s) = %v, want %v", c.depth, c.parent, c.kind, got, c.want)
		}
	}
}
