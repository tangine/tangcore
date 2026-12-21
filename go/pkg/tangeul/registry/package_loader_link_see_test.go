//ff:func feature=tangdown type=util control=sequence
//ff:what TestPackageLoaderLinkSee — a Go path is left out, an unreadable package recorded, a package on the active path is a load cycle, another TANGDOWN package is loaded
package registry

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestPackageLoaderLinkSee(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "app", "a.md"), "## tangdown:Subject\n- this document is `a` of `app`\n\n## tangdown:Cases\n- in case of `x`\n  1. `r` is a general rule\n")
	writeTestFile(t, filepath.Join(root, "lib", "l.md"), "## tangdown:Subject\n- this document is `l` of `lib`\n\n## tangdown:Cases\n- in case of `y`\n  1. `r` is a general rule\n")
	writeTestFile(t, filepath.Join(root, "gopkg", "x.go"), "package gopkg\n")
	writeTestFile(t, filepath.Join(root, "bad", "z.md"), "## tangdown:Subject\n")
	if err := os.Chmod(filepath.Join(root, "bad", "z.md"), 0o000); err != nil {
		t.Fatal(err)
	}
	app := filepath.Join(root, "app")
	p := &tangdownPackage{Dir: app, Abs: app}
	d := &packageDoc{Path: filepath.Join(app, "a.md"), Tangdown: make(map[string]*tangdownPackage)}
	l := &packageLoader{pkgs: map[string]*tangdownPackage{app: p}, stack: []*tangdownPackage{p}}
	l.linkSee(p, d, ast.See{Alias: "gopkg", Package: "../gopkg"})
	l.linkSee(p, d, ast.See{Alias: "bad", Package: "../bad"})
	l.linkSee(p, d, ast.See{Alias: "self", Package: ".", Line: 3})
	l.linkSee(p, d, ast.See{Alias: "lib", Package: "../lib"})
	if _, ok := d.Tangdown["gopkg"]; ok {
		t.Fatal("a Go package must not be linked")
	}
	if bad := d.Tangdown["bad"]; bad == nil || bad.Err == nil {
		t.Fatalf("bad = %+v", bad)
	}
	if d.Tangdown["self"] != p || len(l.cycles) != 1 || l.cycles[0].Code != diag.CodePackageLoad || l.cycles[0].Pos.Line != 3 {
		t.Fatalf("self = %v, cycles = %v", d.Tangdown["self"], l.cycles)
	}
	if lib := d.Tangdown["lib"]; lib == nil || len(lib.Docs) != 1 || l.pkgs[filepath.Join(root, "lib")] != lib {
		t.Fatalf("lib = %+v", lib)
	}
}
