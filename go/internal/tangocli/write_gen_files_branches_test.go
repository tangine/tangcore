//ff:func feature=cli type=command control=sequence
//ff:what TestWriteGenFilesBranches — writeGenFiles writes files under out and fails when a folder or a file cannot be made
package tangocli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/translatego"
)

// TestWriteGenFilesBranches writes one file, then fails on an out that is a
// file (MkdirAll) and on a file path taken by a folder (WriteFile).
func TestWriteGenFilesBranches(t *testing.T) {
	root, out := t.TempDir(), t.TempDir()
	files := []translatego.File{{Path: filepath.Join(root, "shop", "order.go"), Source: "package shop\n"}}
	if err := writeGenFiles(root, out, files); err != nil {
		t.Fatalf("writeGenFiles: %v", err)
	}
	if b, err := os.ReadFile(filepath.Join(out, "shop", "order.go")); err != nil || string(b) != "package shop\n" {
		t.Errorf("shop/order.go = %q, %v", b, err)
	}
	file := filepath.Join(t.TempDir(), "file")
	writeCheckFile(t, file, "x\n")
	if err := writeGenFiles(root, file, files); err == nil {
		t.Error("out is a file: err = nil")
	}
	taken := t.TempDir()
	if err := os.MkdirAll(filepath.Join(taken, "shop", "order.go"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := writeGenFiles(root, taken, files); err == nil {
		t.Error("file taken by a folder: err = nil")
	}
}
