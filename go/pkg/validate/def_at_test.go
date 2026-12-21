//ff:func feature=tangdown type=validator control=sequence
//ff:what TestDefAt — defAt is the statement span of an ast.Definition
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestDefAt checks the span defAt builds from the statement position.
func TestDefAt(t *testing.T) {
	if got := defAt(ast.Definition{Line: 3, Col: 2, EndLine: 4, EndCol: 9}); got != (ast.Span{Line: 3, Col: 2, EndLine: 4, EndCol: 9}) {
		t.Errorf("defAt = %+v", got)
	}
}
