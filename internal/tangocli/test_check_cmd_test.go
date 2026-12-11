//ff:func feature=cli type=command control=sequence
//ff:what TestCheckCmdTransferOK — check on the clean judgment-only transfer .geul fixture prints "ok" and returns no error
package tangocli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

// TestCheckCmdTransferOK saves the clean judgment-only transfer fixture to a .geul file and
// runs "tango check md" against it, expecting a single "ok" line on stdout with no
// error.
func TestCheckCmdTransferOK(t *testing.T) {
	path := filepath.Join(stubbedDir(t), "transfer.geul")
	saveTangeul(t, path, buildJudgeTransferDoc())

	cmd := NewRootCmd()
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs([]string{"check", "md", path})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute: %v (stderr: %s)", err, errOut.String())
	}
	if got := strings.TrimSpace(out.String()); got != "ok" {
		t.Errorf("stdout = %q, want %q", got, "ok")
	}
}
