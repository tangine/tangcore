//ff:func feature=tango type=validator control=sequence
//ff:what TestWarnAt — warnAt is a warning placed on the given span
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// TestWarnAt checks the severity, code, message and span of warnAt.
func TestWarnAt(t *testing.T) {
	d := warnAt("a.md", ast.Span{Line: 2, Col: 5, EndLine: 2, EndCol: 9}, "TGL-001", "x %d", 1)
	if d.Severity != diag.Warning || d.Code != "TGL-001" || d.Path != "a.md" || d.Message != "x 1" || d.Pos != (diag.Pos{Line: 2, Col: 5}) || d.End != (diag.Pos{Line: 2, Col: 9}) {
		t.Errorf("warnAt = %+v", d)
	}
}
