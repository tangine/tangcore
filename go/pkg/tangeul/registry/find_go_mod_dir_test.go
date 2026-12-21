//ff:func feature=tangdown type=util control=sequence
//ff:what TestFindGoModDir — walks up to the nearest go.mod, and fails at the filesystem root
package registry

import (
	"path/filepath"
	"testing"
)

func TestFindGoModDir(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "m", "go.mod"), "module example.com/m\n")
	got, err := findGoModDir(filepath.Join(root, "m", "a", "b"))
	if err != nil || got != filepath.Join(root, "m") {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := findGoModDir(root); err == nil {
		t.Fatal("no go.mod above a temp directory must be an error")
	}
}
