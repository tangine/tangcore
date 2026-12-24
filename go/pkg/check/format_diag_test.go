//ff:func feature=check type=test control=sequence
//ff:what TestFormatDiag — formatDiag renders "path:line:col: CODE severity: message" for errors, warnings and unknown positions
package check

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// TestFormatDiag renders an error with a position and a warning without one.
func TestFormatDiag(t *testing.T) {
	e := diagnostic.Diagnostic{Code: "TGV-002", Level: diagnostic.LevelCheck, Pos: diagnostic.Pos{File: "a.md", Line: 9, Col: 6}, Message: "dup"}
	if got, want := formatDiag(e), "a.md:9:6: TGV-002 error: dup"; got != want {
		t.Errorf("error = %q, want %q", got, want)
	}
	w := diag.Warnf(diag.CodePackageDirName, "b.md", 0, "pkg")
	if got, want := formatDiag(w), "b.md:0:0: TGL-005 warning: pkg"; got != want {
		t.Errorf("warning = %q, want %q", got, want)
	}
}
