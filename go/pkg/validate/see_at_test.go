//ff:func feature=tango type=validator control=sequence
//ff:what TestSeeAt — seeAt is the statement span of an ast.See
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestSeeAt checks the span seeAt builds from the statement position.
func TestSeeAt(t *testing.T) {
	if got := seeAt(ast.See{Line: 3, Col: 2, EndLine: 4, EndCol: 9}); got != (ast.Span{Line: 3, Col: 2, EndLine: 4, EndCol: 9}) {
		t.Errorf("seeAt = %+v", got)
	}
}
