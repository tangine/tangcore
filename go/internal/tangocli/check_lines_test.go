//ff:func feature=cli type=command control=sequence
//ff:what TestCheckLines — checkLines formats every diagnostic and reports failed only when one is an error
package tangocli

import (
	"path/filepath"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// TestCheckLines formats a warning alone (not failed) and a warning with an
// error (failed, both lines).
func TestCheckLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.md")
	warn := diag.Warnf("TGL-001", path, 1, "a warning")
	if lines, failed := checkLines(diag.List{warn}); failed || len(lines) != 1 {
		t.Errorf("warning only = %q, %v; want one line, not failed", lines, failed)
	}
	if lines, failed := checkLines(diag.List{warn, diag.Errorf("TGV-001", path, 2, "an error")}); !failed || len(lines) != 2 {
		t.Errorf("with error = %q, %v; want two lines, failed", lines, failed)
	}
}
