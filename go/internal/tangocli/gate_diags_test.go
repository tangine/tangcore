//ff:func feature=cli type=command control=sequence
//ff:what TestGateDiags — gateDiags returns the lines as an error when one is an error and prints warnings to stderr otherwise
package tangocli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// TestGateDiags covers gateDiags's two branches: an error diagnostic gives an
// error holding its line; a warning alone gives nil and goes to stderr.
func TestGateDiags(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.md")
	cmd := &cobra.Command{}
	var stderr bytes.Buffer
	cmd.SetErr(&stderr)
	if err := gateDiags(cmd, diag.List{diag.Errorf("TGV-001", path, 1, "an error")}); err == nil || !strings.Contains(err.Error(), "TGV-001") {
		t.Errorf("error diagnostic: err = %v, want the TGV-001 line", err)
	}
	if err := gateDiags(cmd, diag.List{diag.Warnf("TGL-001", path, 1, "a warning")}); err != nil || !strings.Contains(stderr.String(), "TGL-001") {
		t.Errorf("warning: err = %v, stderr %q; want nil and the TGL-001 line", err, stderr.String())
	}
}
