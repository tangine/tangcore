//ff:func feature=tangdown type=validator control=sequence
//ff:what TestWarnAt — warnAt is a warning placed on the given span
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// TestWarnAt checks the severity, code, message and span of warnAt.
func TestWarnAt(t *testing.T) {
	d := warnAt("a.md", ast.Span{Line: 2, Col: 5, EndLine: 2, EndCol: 9}, "TGL-001", "x %d", 1)
	if d.Level != diagnostic.LevelLint || d.Code != "TGL-001" || d.File != "a.md" || d.Message != "x 1" || d.Pos != (diagnostic.Pos{File: "a.md", Line: 2, Col: 5}) || d.End != (diagnostic.Pos{Line: 2, Col: 9}) {
		t.Errorf("warnAt = %+v", d)
	}
}
