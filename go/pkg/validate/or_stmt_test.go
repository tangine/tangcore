//ff:func feature=tango type=validator control=sequence
//ff:what TestOrStmt — the sub span when located, else the statement span
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestOrStmt covers both branches of orStmt.
func TestOrStmt(t *testing.T) {
	sub, stmt := ast.Span{Line: 2, Col: 5, EndLine: 2, EndCol: 9}, ast.Span{Line: 2, Col: 1, EndLine: 2, EndCol: 30}
	if got := orStmt(sub, stmt); got != sub {
		t.Errorf("located = %+v", got)
	}
	if got := orStmt(ast.Span{}, stmt); got != stmt {
		t.Errorf("unlocated = %+v", got)
	}
}
