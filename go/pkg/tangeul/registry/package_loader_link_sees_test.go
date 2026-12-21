//ff:func feature=tangdown type=util control=sequence
//ff:what TestPackageLoaderLinkSees — every See of every document of a package is resolved
package registry

import (
	"path/filepath"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestPackageLoaderLinkSees(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "one", "o.md"), "## tangdown:Subject\n- this document is `o` of `one`\n")
	writeTestFile(t, filepath.Join(root, "two", "w.md"), "## tangdown:Subject\n- this document is `w` of `two`\n")
	app := filepath.Join(root, "app")
	a := &packageDoc{Tangdown: make(map[string]*tangdownPackage), AST: &ast.Document{Sees: []ast.See{
		{Alias: "one", Package: "../one"},
		{Alias: "go", Package: "../none"},
	}}}
	b := &packageDoc{Tangdown: make(map[string]*tangdownPackage), AST: &ast.Document{Sees: []ast.See{
		{Alias: "two", Package: "../two"},
	}}}
	p := &tangdownPackage{Dir: app, Abs: app, Docs: []*packageDoc{a, b}}
	l := &packageLoader{pkgs: make(map[string]*tangdownPackage)}
	l.linkSees(p)
	if len(a.Tangdown) != 1 || a.Tangdown["one"] == nil || len(b.Tangdown) != 1 || b.Tangdown["two"] == nil {
		t.Fatalf("a = %v, b = %v", a.Tangdown, b.Tangdown)
	}
}
