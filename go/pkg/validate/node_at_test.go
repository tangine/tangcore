//ff:func feature=tangdown type=validator control=sequence
//ff:what TestNodeAt — nodeAt is the statement span of an ast.Node
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestNodeAt checks the span nodeAt builds from the statement position.
func TestNodeAt(t *testing.T) {
	if got := nodeAt(ast.Node{Line: 3, Col: 2, EndLine: 4, EndCol: 9}); got != (ast.Span{Line: 3, Col: 2, EndLine: 4, EndCol: 9}) {
		t.Errorf("nodeAt = %+v", got)
	}
}
