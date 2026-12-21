//ff:func feature=check type=test control=sequence
//ff:what TestCheckCmdTransferOK — check on the clean judgment-only transfer .geul fixture prints "ok" and returns no error
package check

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

// TestCheckCmdTransferOK saves the clean judgment-only transfer fixture to a .geul file and
// runs "tangdown check md" against it, expecting a single "ok" line on stdout with no
// error.
func TestCheckCmdTransferOK(t *testing.T) {
	path := filepath.Join(stubbedDir(t), "transfer.geul")
	saveTangeul(t, path, buildJudgeTransferDoc())

	var out bytes.Buffer
	var cliErr bytes.Buffer
	if code := runCLI(t, []string{"check", "md", path}, &out, &cliErr); code != 0 {
		t.Fatalf("exit %d: %s", code, cliErr.String())
	}
	if got := strings.TrimSpace(out.String()); got != "ok" {
		t.Errorf("stdout = %q, want %q", got, "ok")
	}
}
