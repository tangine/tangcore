//ff:func feature=cli type=command control=sequence
//ff:what TestRunRoot — bare `tango` prints the root help text and succeeds
package tangocli

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunRoot(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := Execute(nil, &out, &errOut); code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Available Commands:") {
		t.Errorf("expected help text on stdout, got %q", out.String())
	}
}
