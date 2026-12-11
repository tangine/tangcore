//ff:func feature=cli type=command control=sequence
//ff:what assertExecute — runs Execute on args and checks exit code, single-occurrence message, and usage presence
package tangocli

import (
	"bytes"
	"strings"
	"testing"
)

// assertExecute runs Execute(args) and fails t unless the exit code is
// wantCode, wantMsg (when non-empty) appears exactly once on stderr, and the
// usage block is present exactly when wantUsage.
func assertExecute(t *testing.T, args []string, wantCode int, wantMsg string, wantUsage bool) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := Execute(args, &out, &errOut)
	stderr := errOut.String()
	if code != wantCode {
		t.Fatalf("exit code = %d, want %d (stderr: %s)", code, wantCode, stderr)
	}
	if wantMsg != "" && strings.Count(stderr, wantMsg) != 1 {
		t.Errorf("stderr should contain %q exactly once:\n%s", wantMsg, stderr)
	}
	if got := strings.Contains(stderr, "Usage:"); got != wantUsage {
		t.Errorf("usage shown = %v, want %v:\n%s", got, wantUsage, stderr)
	}
}
