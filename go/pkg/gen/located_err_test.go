//ff:func feature=tango type=validator control=sequence
//ff:what TestLocatedErr — the error sits at the sub span when located, else at the statement
package gen

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// TestLocatedErr covers both branches of locatedErr.
func TestLocatedErr(t *testing.T) {
	stmt := ast.Span{Line: 2, Col: 1, EndLine: 2, EndCol: 40}
	d := locatedErr("TGV-033", "a.md", ast.Span{Line: 2, Col: 5, EndLine: 2, EndCol: 9}, stmt, "x %d", 1)
	if d.Severity != diag.Error || d.Code != "TGV-033" || d.Message != "x 1" || d.Pos != (diag.Pos{Line: 2, Col: 5}) || d.End != (diag.Pos{Line: 2, Col: 9}) {
		t.Errorf("sub located = %+v", d)
	}
	d = locatedErr("TGV-033", "a.md", ast.Span{}, stmt, "x")
	if d.Pos != (diag.Pos{Line: 2, Col: 1}) || d.End != (diag.Pos{Line: 2, Col: 40}) {
		t.Errorf("statement = %+v", d)
	}
}
