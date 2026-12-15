//ff:func feature=cli type=command control=sequence
//ff:what TestFormatDiag — formatDiag renders "path:line:col: CODE severity: message" for errors, warnings and unknown positions
package tangocli

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// TestFormatDiag renders an error with a position and a warning without one.
func TestFormatDiag(t *testing.T) {
	e := diag.Diagnostic{Code: "TGV-002", Severity: diag.Error, Path: "a.md", Pos: diag.Pos{Line: 9, Col: 6}, Message: "dup"}
	if got, want := formatDiag(e), "a.md:9:6: TGV-002 error: dup"; got != want {
		t.Errorf("error = %q, want %q", got, want)
	}
	w := diag.Warnf(diag.CodePackageDirName, "b.md", 0, "pkg")
	if got, want := formatDiag(w), "b.md:0:0: TGL-005 warning: pkg"; got != want {
		t.Errorf("warning = %q, want %q", got, want)
	}
}
