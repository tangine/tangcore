//ff:func feature=tangdown type=util control=sequence
//ff:what TestPackageLoaderLoad — a package reached twice (a diamond) is read once and shared
package registry

import (
	"path/filepath"
	"testing"
)

func TestPackageLoaderLoad(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "app", "a.md"), "## tangdown:Subject\n- this document is `a` of `app`\n\n## tangdown:See\n- see `one` from `../lib`\n- see `two` from `./../lib`\n\n## tangdown:Cases\n- in case of `x`\n  1. `r` is a general rule\n")
	writeTestFile(t, filepath.Join(root, "lib", "l.md"), "## tangdown:Subject\n- this document is `l` of `lib`\n\n## tangdown:Cases\n- in case of `y`\n  1. `r` is a general rule\n")
	l := &packageLoader{pkgs: make(map[string]*tangdownPackage)}
	app := l.load(filepath.Join(root, "app"), filepath.Join(root, "app"))
	d := app.Docs[0]
	if len(l.pkgs) != 2 || d.Tangdown["one"] == nil || d.Tangdown["one"] != d.Tangdown["two"] {
		t.Fatalf("pkgs = %v, tangdown = %v", l.pkgs, d.Tangdown)
	}
	if len(l.stack) != 0 || l.cycles != nil {
		t.Fatalf("stack = %v, cycles = %v", l.stack, l.cycles)
	}
}
