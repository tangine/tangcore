//ff:func feature=cli type=command control=iteration dimension=1
//ff:what TestReportError — reportError maps nil/usage/other errors to 0/2/1 and prints usage only for usage errors
package tangocli

import (
	"errors"
	"testing"

	"github.com/spf13/cobra"
)

// TestReportError covers every branch: nil (silent, 0), a usageError with and
// without a command (message plus usage block when a command is known, 2), and
// a plain error (bare message once, 1).
func TestReportError(t *testing.T) {
	cmd := &cobra.Command{Use: "demo <x>"}
	tests := []struct {
		name      string
		cmd       *cobra.Command
		err       error
		wantCode  int
		wantOut   string
		wantUsage bool
	}{
		{"nil", cmd, nil, 0, "", false},
		{"usage with cmd", cmd, &usageError{err: errors.New("bad args")}, 2, "Error: bad args\n", true},
		{"usage without cmd", nil, &usageError{err: errors.New("bad args")}, 2, "Error: bad args\n", false},
		{"plain", cmd, errors.New("x.md:3: boom"), 1, "x.md:3: boom\n", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertReportError(t, tt.cmd, tt.err, tt.wantCode, tt.wantOut, tt.wantUsage)
		})
	}
}
