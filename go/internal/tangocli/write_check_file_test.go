//ff:func feature=cli type=command control=sequence
//ff:what writeCheckFile — test helper that writes a file for the check tests, creating its directory
package tangocli

import (
	"os"
	"path/filepath"
	"testing"
)

// writeCheckFile writes src to path (mode 0644), creating the parent
// directories, and fails the test on error.
func writeCheckFile(t *testing.T, path, src string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
}
