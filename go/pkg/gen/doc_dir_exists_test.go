//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what TestDocDirExists — no path, a missing directory and a file in place of the directory are false; an existing directory is true
package gen

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestDocDirExists covers every branch of docDirExists.
func TestDocDirExists(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	cases := map[string]bool{
		"":                                 false,
		filepath.Join(dir, "none", "a.md"): false,
		filepath.Join(file, "a.md"):        false,
		filepath.Join(dir, "a.md"):         true,
	}
	for path, want := range cases {
		if got := docDirExists(&ast.Document{Path: path}); got != want {
			t.Errorf("docDirExists(%q) = %v, want %v", path, got, want)
		}
	}
}
