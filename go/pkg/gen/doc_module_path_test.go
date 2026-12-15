//ff:func feature=tango type=codegen control=sequence
//ff:what TestDocModulePath — a document under a go.mod gets its module; no path, a missing directory or no go.mod give ""
package gen

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestDocModulePath(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/m\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "pol"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := docModulePath(&ast.Document{Path: filepath.Join(root, "pol", "p.md")}); got != "example.com/m" {
		t.Errorf("under go.mod: got %q", got)
	}
	if got := docModulePath(&ast.Document{}); got != "" {
		t.Errorf("no path: got %q", got)
	}
	if got := docModulePath(&ast.Document{Path: filepath.Join(root, "nodir", "p.md")}); got != "" {
		t.Errorf("missing dir: got %q", got)
	}
	bare := t.TempDir()
	if got := docModulePath(&ast.Document{Path: filepath.Join(bare, "p.md")}); got != "" {
		t.Errorf("no go.mod: got %q (a go.mod above the temp dir?)", got)
	}
}
