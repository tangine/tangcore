//ff:func feature=tangdown type=validator control=sequence
//ff:what TestAttackAt — attackAt is the statement span of an ast.Attack
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestAttackAt checks the span attackAt builds from the statement position.
func TestAttackAt(t *testing.T) {
	if got := attackAt(ast.Attack{Line: 3, Col: 2, EndLine: 4, EndCol: 9}); got != (ast.Span{Line: 3, Col: 2, EndLine: 4, EndCol: 9}) {
		t.Errorf("attackAt = %+v", got)
	}
}
