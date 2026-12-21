//ff:func feature=tangdown type=validator control=sequence
//ff:what TestRequireAt — requireAt is the statement span of an ast.Require
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestRequireAt checks the span requireAt builds from the statement position.
func TestRequireAt(t *testing.T) {
	if got := requireAt(ast.Require{Line: 3, Col: 2, EndLine: 4, EndCol: 9}); got != (ast.Span{Line: 3, Col: 2, EndLine: 4, EndCol: 9}) {
		t.Errorf("requireAt = %+v", got)
	}
}
