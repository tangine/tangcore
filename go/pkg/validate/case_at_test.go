//ff:func feature=tangdown type=validator control=sequence
//ff:what TestCaseAt — caseAt is the statement span of an ast.Case
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestCaseAt checks the span caseAt builds from the statement position.
func TestCaseAt(t *testing.T) {
	if got := caseAt(ast.Case{Line: 3, Col: 2, EndLine: 4, EndCol: 9}); got != (ast.Span{Line: 3, Col: 2, EndLine: 4, EndCol: 9}) {
		t.Errorf("caseAt = %+v", got)
	}
}
