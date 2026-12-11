//ff:func feature=tango type=util control=sequence
//ff:what TestPackageLoaderLoad — a package reached twice (a diamond) is read once and shared
package registry

import (
	"path/filepath"
	"testing"
)

func TestPackageLoaderLoad(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "app", "a.md"), "## tango:Subject\n- this document is `a` of `app`\n\n## tango:See\n- see `one` from `../lib`\n- see `two` from `./../lib`\n\n## tango:Cases\n- in case of `x`\n  1. `r` is a general rule\n")
	writeTestFile(t, filepath.Join(root, "lib", "l.md"), "## tango:Subject\n- this document is `l` of `lib`\n\n## tango:Cases\n- in case of `y`\n  1. `r` is a general rule\n")
	l := &packageLoader{pkgs: make(map[string]*tangoPackage)}
	app := l.load(filepath.Join(root, "app"), filepath.Join(root, "app"))
	d := app.Docs[0]
	if len(l.pkgs) != 2 || d.Tango["one"] == nil || d.Tango["one"] != d.Tango["two"] {
		t.Fatalf("pkgs = %v, tango = %v", l.pkgs, d.Tango)
	}
	if len(l.stack) != 0 || l.cycles != nil {
		t.Fatalf("stack = %v, cycles = %v", l.stack, l.cycles)
	}
}
