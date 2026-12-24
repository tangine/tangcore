//ff:func feature=tangdown type=validator control=sequence
//ff:what TestLocated — the diagnostic moves to the sub span when located, else to the statement
package registry

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// TestLocated covers both branches of located.
func TestLocated(t *testing.T) {
	d := diag.Errorf("TGV-030", "a.md", 1, "x")
	stmt := ast.Span{Line: 2, Col: 1, EndLine: 2, EndCol: 30}
	got := located(d, ast.Span{Line: 2, Col: 5, EndLine: 2, EndCol: 9}, stmt)
	if got.Code != "TGV-030" || got.Pos != (diagnostic.Pos{File: "a.md", Line: 2, Col: 5}) || got.End != (diagnostic.Pos{Line: 2, Col: 9}) {
		t.Errorf("sub = %+v", got)
	}
	got = located(d, ast.Span{}, stmt)
	if got.Pos != (diagnostic.Pos{File: "a.md", Line: 2, Col: 1}) || got.End != (diagnostic.Pos{Line: 2, Col: 30}) {
		t.Errorf("statement = %+v", got)
	}
}
