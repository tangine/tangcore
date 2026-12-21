//ff:func feature=tangdown type=validator control=sequence
//ff:what TestNameAt — a located name span is kept; otherwise the statement position is used
package registry

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestNameAt covers both branches of nameAt.
func TestNameAt(t *testing.T) {
	name := ast.Span{Line: 4, Col: 3, EndLine: 4, EndCol: 8}
	if got := nameAt(name, 4, 1, 4, 20); got != name {
		t.Errorf("located = %+v", got)
	}
	if got := nameAt(ast.Span{}, 4, 1, 4, 20); got != (ast.Span{Line: 4, Col: 1, EndLine: 4, EndCol: 20}) {
		t.Errorf("statement = %+v", got)
	}
}
