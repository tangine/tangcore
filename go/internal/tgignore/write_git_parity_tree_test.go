//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what writeGitParityTree — lays out the git parity tree in a directory
package tgignore

import (
	"os"
	"path/filepath"
	"testing"
)

func writeGitParityTree(t *testing.T, dir string) {
	t.Helper()
	for _, rel := range gitTree() {
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
