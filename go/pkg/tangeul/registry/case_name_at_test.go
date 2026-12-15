//ff:func feature=tango type=validator control=sequence
//ff:what TestCaseNameAt — the case's name span when located, else its statement
package registry

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestCaseNameAt checks a case with and without a located name.
func TestCaseNameAt(t *testing.T) {
	name := ast.Span{Line: 3, Col: 14, EndLine: 3, EndCol: 20}
	if got := caseNameAt(ast.Case{NameSpan: name, Line: 3, Col: 1, EndLine: 3, EndCol: 20}); got != name {
		t.Errorf("located name = %+v", got)
	}
	if got := caseNameAt(ast.Case{Line: 3, Col: 1, EndLine: 3, EndCol: 20}); got != (ast.Span{Line: 3, Col: 1, EndLine: 3, EndCol: 20}) {
		t.Errorf("statement = %+v", got)
	}
}
