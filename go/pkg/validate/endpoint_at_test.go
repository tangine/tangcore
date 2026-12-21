//ff:func feature=tangdown type=validator control=sequence
//ff:what TestEndpointAt — endpointAt is the statement span of an ast.Endpoint
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestEndpointAt checks the span endpointAt builds from the statement position.
func TestEndpointAt(t *testing.T) {
	if got := endpointAt(ast.Endpoint{Line: 3, Col: 2, EndLine: 4, EndCol: 9}); got != (ast.Span{Line: 3, Col: 2, EndLine: 4, EndCol: 9}) {
		t.Errorf("endpointAt = %+v", got)
	}
}
