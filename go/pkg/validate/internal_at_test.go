//ff:func feature=tangdown type=validator control=sequence
//ff:what TestInternalAt — internalAt is the statement span of an ast.Internal
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestInternalAt checks the span internalAt builds from the statement position.
func TestInternalAt(t *testing.T) {
	if got := internalAt(ast.Internal{Line: 3, Col: 2, EndLine: 4, EndCol: 9}); got != (ast.Span{Line: 3, Col: 2, EndLine: 4, EndCol: 9}) {
		t.Errorf("internalAt = %+v", got)
	}
}
