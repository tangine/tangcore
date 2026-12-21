//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what writeTree — test helper that writes files (slash paths relative to a root) and their directories
package translatego

import (
	"os"
	"path/filepath"
	"testing"
)

// writeTree writes every file of files (slash path relative to root → text)
// under root, making its directories.
func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
