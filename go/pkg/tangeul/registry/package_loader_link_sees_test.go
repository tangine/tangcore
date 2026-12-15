//ff:func feature=tango type=util control=sequence
//ff:what TestPackageLoaderLinkSees — every See of every document of a package is resolved
package registry

import (
	"path/filepath"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestPackageLoaderLinkSees(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "one", "o.md"), "## tango:Subject\n- this document is `o` of `one`\n")
	writeTestFile(t, filepath.Join(root, "two", "w.md"), "## tango:Subject\n- this document is `w` of `two`\n")
	app := filepath.Join(root, "app")
	a := &packageDoc{Tango: make(map[string]*tangoPackage), AST: &ast.Document{Sees: []ast.See{
		{Alias: "one", Package: "../one"},
		{Alias: "go", Package: "../none"},
	}}}
	b := &packageDoc{Tango: make(map[string]*tangoPackage), AST: &ast.Document{Sees: []ast.See{
		{Alias: "two", Package: "../two"},
	}}}
	p := &tangoPackage{Dir: app, Abs: app, Docs: []*packageDoc{a, b}}
	l := &packageLoader{pkgs: make(map[string]*tangoPackage)}
	l.linkSees(p)
	if len(a.Tango) != 1 || a.Tango["one"] == nil || len(b.Tango) != 1 || b.Tango["two"] == nil {
		t.Fatalf("a = %v, b = %v", a.Tango, b.Tango)
	}
}
