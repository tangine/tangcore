//ff:func feature=tango type=validator control=sequence
//ff:what TestExecAt — execAt is the statement span of an ast.Exec
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestExecAt checks the span execAt builds from the statement position.
func TestExecAt(t *testing.T) {
	if got := execAt(ast.Exec{Line: 3, Col: 2, EndLine: 4, EndCol: 9}); got != (ast.Span{Line: 3, Col: 2, EndLine: 4, EndCol: 9}) {
		t.Errorf("execAt = %+v", got)
	}
}
