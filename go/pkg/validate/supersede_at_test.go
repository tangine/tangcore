//ff:func feature=tango type=validator control=sequence
//ff:what TestSupersedeAt — supersedeAt is the statement span of an ast.Supersede
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestSupersedeAt checks the span supersedeAt builds from the statement position.
func TestSupersedeAt(t *testing.T) {
	if got := supersedeAt(ast.Supersede{Line: 3, Col: 2, EndLine: 4, EndCol: 9}); got != (ast.Span{Line: 3, Col: 2, EndLine: 4, EndCol: 9}) {
		t.Errorf("supersedeAt = %+v", got)
	}
}
