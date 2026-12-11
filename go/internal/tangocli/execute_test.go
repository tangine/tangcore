//ff:func feature=cli type=command control=iteration dimension=1
//ff:what TestExecute — Execute prints each error once, shows usage only for usage mistakes, and maps errors to exit codes 0/1/2
package tangocli

import (
	"path/filepath"
	"testing"
)

// TestExecute runs the whole CLI through Execute for a clean (judgment-only)
// document (exit 0), an invalid document and a missing file (exit 1, message
// once, no usage), and usage mistakes — wrong arg count, unknown flag, unknown subcommand (exit 2,
// message once followed by the usage block).
func TestExecute(t *testing.T) {
	dir := stubbedDir(t)
	okPath := filepath.Join(dir, "transfer.geul")
	saveTangeul(t, okPath, buildJudgeTransferDoc())
	badPath := filepath.Join(dir, "bad.geul")
	saveTangeul(t, badPath, buildLintErrorDoc())
	tests := []struct {
		name      string
		args      []string
		wantCode  int
		wantMsg   string
		wantUsage bool
	}{
		{"ok", []string{"check", "md", okPath}, 0, "", false},
		{"validation error", []string{"check", "md", badPath}, 1, `undo when "n2" has no preceding do`, false},
		{"missing file", []string{"check", "md", filepath.Join(dir, "none.geul")}, 1, "no such file", false},
		{"arg count", []string{"check", "md"}, 2, "accepts 1 arg(s), received 0", true},
		{"unknown flag", []string{"gen", "--bogus", okPath}, 2, "unknown flag: --bogus", true},
		{"unknown command", []string{"frobnicate"}, 2, `unknown command "frobnicate"`, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertExecute(t, tt.args, tt.wantCode, tt.wantMsg, tt.wantUsage)
		})
	}
}
