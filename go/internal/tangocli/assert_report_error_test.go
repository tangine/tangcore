//ff:func feature=cli type=command control=sequence
//ff:what assertReportError — runs reportError and checks its exit code, output prefix, and usage presence
package tangocli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// assertReportError calls reportError(cmd, err) and fails t unless it returns
// wantCode, its output starts with wantOut, and the usage block is present
// exactly when wantUsage.
func assertReportError(t *testing.T, cmd *cobra.Command, err error, wantCode int, wantOut string, wantUsage bool) {
	t.Helper()
	var w bytes.Buffer
	if code := reportError(&w, cmd, err); code != wantCode {
		t.Fatalf("code = %d, want %d", code, wantCode)
	}
	if !strings.HasPrefix(w.String(), wantOut) {
		t.Errorf("output = %q, want prefix %q", w.String(), wantOut)
	}
	if got := strings.Contains(w.String(), "Usage:"); got != wantUsage {
		t.Errorf("usage shown = %v, want %v: %q", got, wantUsage, w.String())
	}
}
