//ff:func feature=tangdown type=validator control=sequence
//ff:what TestFieldAt — fieldAt is the statement span of an ast.Field
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestFieldAt checks the span fieldAt builds from the statement position.
func TestFieldAt(t *testing.T) {
	if got := fieldAt(ast.Field{Line: 3, Col: 2, EndLine: 4, EndCol: 9}); got != (ast.Span{Line: 3, Col: 2, EndLine: 4, EndCol: 9}) {
		t.Errorf("fieldAt = %+v", got)
	}
}
