//ff:func feature=tangdown type=util control=sequence
//ff:what TestWrite — Write writes go.mod and copies go.sum, and propagates GoMod, go.mod write and go.sum read errors
package demomod

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestWrite covers every branch of Write.
func TestWrite(t *testing.T) {
	root, dir := t.TempDir(), t.TempDir()
	if err := Write(dir, "m", root); err == nil {
		t.Fatal("missing checkout go.mod: expected error")
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module x\n\nrequire "+tangineModule+" v0.9.1\nrequire "+tangstdModule+" v0.1.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Write(filepath.Join(dir, "absent"), "m", root); err == nil {
		t.Fatal("unwritable dir: expected error")
	}
	if err := Write(dir, "m", root); err == nil {
		t.Fatal("missing go.sum: expected error")
	}
	if err := os.WriteFile(filepath.Join(root, "go.sum"), []byte("sum\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Write(dir, "m", root); err != nil {
		t.Fatal(err)
	}
	mod, _ := os.ReadFile(filepath.Join(dir, "go.mod"))
	sum, _ := os.ReadFile(filepath.Join(dir, "go.sum"))
	if !strings.HasPrefix(string(mod), "module m\n") || string(sum) != "sum\n" {
		t.Errorf("go.mod = %q, go.sum = %q", mod, sum)
	}
}
