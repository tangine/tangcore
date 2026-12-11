//ff:func feature=cli type=command control=sequence
//ff:what TestGenPackages — genPackages generates a directory's packages or a .md's package under -o and fails without -o or when translation fails
package tangocli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestGenPackages generates writeGenTree as a directory and through one .md,
// and covers the missing -o and the translation error (a tree outside any Go
// module).
func TestGenPackages(t *testing.T) {
	genGoEnv(t)
	tree, nomodTree := writeGenTree(t, true), writeGenTree(t, false)
	if err := genPackages(tree, true, ""); err == nil || !strings.Contains(err.Error(), "-o/--out is required") {
		t.Errorf("no -o: err = %v", err)
	}
	out := t.TempDir()
	if err := genPackages(tree, true, out); err != nil {
		t.Fatalf("directory: %v", err)
	}
	if _, err := os.Stat(filepath.Join(out, "shop", "order.go")); err != nil {
		t.Errorf("shop/order.go: %v", err)
	}
	mdOut := t.TempDir()
	if err := genPackages(filepath.Join(tree, "bank", "account.md"), false, mdOut); err != nil {
		t.Fatalf(".md: %v", err)
	}
	if _, err := os.Stat(filepath.Join(mdOut, "account.go")); err != nil {
		t.Errorf("account.go: %v", err)
	}
	if err := genPackages(nomodTree, true, t.TempDir()); err == nil {
		t.Error("no module: err = nil, want the translation error")
	}
}
