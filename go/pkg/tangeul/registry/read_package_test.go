//ff:func feature=tango type=util control=sequence
//ff:what TestReadPackage — readable documents in name order, an unreadable one as diagnostics, an unreadable directory as Err
package registry

import (
	"path/filepath"
	"testing"
)

func TestReadPackage(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	if p := readPackage(missing, missing); p.Err == nil || p.Docs != nil {
		t.Fatalf("missing directory: %+v", p)
	}
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "a.md"), "## tango:Subject\n- this document is `a` of `app`\n\n## tango:Cases\n- in case of `x`\n  1. `r` is a general rule\n")
	writeTestFile(t, filepath.Join(dir, "b.md"), "## tango:Subject\n- this document is `b` of `app`\n")
	writeTestFile(t, filepath.Join(dir, "c.md"), "## tango:Subject\n- this document is `c` of `app`\n\n## tango:Cases\n- in case of `y`\n  1. `s` is a general rule\n")
	p := readPackage(dir, dir)
	if p.Err != nil || len(p.Docs) != 2 || len(p.Diags) == 0 {
		t.Fatalf("package: %+v", p)
	}
	if p.Docs[0].Path != filepath.Join(dir, "a.md") || p.Docs[1].AST.Subject != "c" || p.Docs[1].Tango == nil {
		t.Fatalf("docs: %+v, %+v", p.Docs[0], p.Docs[1])
	}
}
