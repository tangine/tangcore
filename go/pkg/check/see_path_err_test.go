//ff:func feature=check type=test control=sequence
//ff:what TestSeePathErr — seePathErr places the error on the See's package span
package check

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// TestSeePathErr checks the code, message and span of seePathErr's error.
func TestSeePathErr(t *testing.T) {
	s := ast.See{Alias: "bank", PackageSpan: ast.Span{Line: 7, Col: 19, EndLine: 7, EndCol: 28}}
	d := seePathErr("a.md", s, "TGV-039", "see %q", s.Alias)
	if d.Code != "TGV-039" || d.Level != diagnostic.LevelCheck || d.Pos.Line != 7 || d.Pos.Col != 19 || d.End != (diagnostic.Pos{Line: 7, Col: 28}) || d.Message != `see "bank"` {
		t.Errorf("seePathErr = %+v", d)
	}
}
