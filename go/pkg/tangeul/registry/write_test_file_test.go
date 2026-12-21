//ff:func feature=tangdown type=util control=sequence
//ff:what writeTestFile — test helper that writes a file, creating its directory
package registry

import (
	"os"
	"path/filepath"
	"testing"
)

// writeTestFile writes content to path (mode 0644), creating the parent
// directories, and fails the test on error.
func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
