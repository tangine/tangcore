//ff:func feature=tangdown type=util control=sequence
//ff:what Resolve imports and callable registrations through the sibling go module
package gen

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"os"
	"path/filepath"
	"testing"
)

func TestGoSourceDir(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "tangdown", "check")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	goDir := filepath.Join(root, "go")
	if err := os.MkdirAll(goDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(goDir, "go.mod"), []byte("module example.org/host\n"), 0644); err != nil {
		t.Fatal(err)
	}
	doc := &ast.Document{Path: filepath.Join(dir, "workflow.tangdown.md")}
	if got := docModulePath(doc); got != "example.org/host" {
		t.Fatal(got)
	}
	if goSourceDir(dir) != goDir {
		t.Fatal("wrong registry lookup directory")
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.org/local\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if got := docModulePath(doc); got != "example.org/local" {
		t.Fatal(got)
	}
}
