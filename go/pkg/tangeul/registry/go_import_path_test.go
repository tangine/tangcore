//ff:func feature=tangdown type=util control=sequence
//ff:what TestGoImportPath — module root, a nested directory, and the go.mod failures
package registry

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGoImportPath(t *testing.T) {
	root := t.TempDir()
	mod := filepath.Join(root, "m")
	writeTestFile(t, filepath.Join(mod, "go.mod"), "module example.com/m\n")
	if got, err := goImportPath(mod); err != nil || got != "example.com/m" {
		t.Fatalf("module root: %q, %v", got, err)
	}
	if got, err := goImportPath(filepath.Join(mod, "a", "b")); err != nil || got != "example.com/m/a/b" {
		t.Fatalf("nested: %q, %v", got, err)
	}
	if _, err := goImportPath(root); err == nil {
		t.Fatal("no go.mod must be an error")
	}
	bare := filepath.Join(root, "bare")
	writeTestFile(t, filepath.Join(bare, "go.mod"), "go 1.22\n")
	if _, err := goImportPath(bare); err == nil {
		t.Fatal("a go.mod without module line must be an error")
	}
	locked := filepath.Join(root, "locked")
	writeTestFile(t, filepath.Join(locked, "go.mod"), "module example.com/l\n")
	if err := os.Chmod(filepath.Join(locked, "go.mod"), 0o000); err != nil {
		t.Fatal(err)
	}
	if _, err := goImportPath(locked); err == nil {
		t.Fatal("an unreadable go.mod must be an error")
	}
}
