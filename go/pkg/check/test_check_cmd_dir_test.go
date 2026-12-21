//ff:func feature=check type=test control=sequence
//ff:what TestCheckCmdPaths — tangdown check md end to end: a directory tree, Korean and English .md files, warnings alone, and the exit status
package check

import (
	"bytes"
	"path/filepath"
	"testing"
)

// TestCheckCmdPaths runs "tangdown check md" through Execute. The tree of
// writeCheckTree fails with exit 1 and its two errors on stderr, one line
// each in "path:line:col: CODE severity: message" form, sorted by path (the
// nested package before orders); its clean Korean document checked alone
// prints "ok"; an English .md with a duplicate node fails with its located
// TGV-002; a package whose only diagnostic is a warning (TGL-005) prints the
// warning on stderr and "ok", exit 0.
func TestCheckCmdPaths(t *testing.T) {
	run := func(path string) (int, string, string) {
		var out, errOut bytes.Buffer
		code := runCLI(t, []string{"check", "md", path}, &out, &errOut)
		return code, out.String(), errOut.String()
	}
	root := writeCheckTree(t)

	code, out, errOut := run(root)
	want := filepath.Join(root, "billing", "nested", "refunds", "r.md") + `:9:6: TGV-002 error: case "refundable": duplicate node name "영수증" (first declared at line 8)` + "\n" +
		filepath.Join(root, "orders", "b.md") + `:7:3: TGV-030 error: case "paid" is also declared by ` + filepath.Join(root, "orders", "a.md") + " of the same package\n"
	if code != 1 || out != "" || errOut != want {
		t.Errorf("tree: exit %d, stdout %q, stderr\n%s\nwant\n%s", code, out, errOut, want)
	}

	if code, out, errOut := run(filepath.Join(root, "orders", "a.md")); code != 0 || out != "ok\n" || errOut != "" {
		t.Errorf("ko file: exit %d, stdout %q, stderr %q", code, out, errOut)
	}

	en := filepath.Join(t.TempDir(), "en.md")
	writeCheckFile(t, en, "# Pay\n\n## tangdown:Subject\n- this document is `pay` of `shop`\n\n## tangdown:Cases\n- in case of `can pay`\n  1. `has card` is a general rule\n  2. `has card` is a general rule\n")
	code, out, errOut = run(en)
	if want := en + `:9:6: TGV-002 error: case "can pay": duplicate node name "has card" (first declared at line 8)` + "\n"; code != 1 || out != "" || errOut != want {
		t.Errorf("en file: exit %d, stdout %q, stderr %q, want %q", code, out, errOut, want)
	}

	pkg := filepath.Join(t.TempDir(), "elsewhere")
	writeCheckFile(t, filepath.Join(pkg, "pay.md"), "# Pay\n\n## tangdown:Subject\n- this document is `pay` of `billing`\n\n## tangdown:Cases\n- in case of `can pay`\n  1. `has card` is a general rule\n")
	code, out, errOut = run(pkg)
	if want := filepath.Join(pkg, "pay.md") + `:4:29: TGL-005 warning: package "billing" differs from its directory name "elsewhere"` + "\n"; code != 0 || out != "ok\n" || errOut != want {
		t.Errorf("warning only: exit %d, stdout %q, stderr %q, want %q", code, out, errOut, want)
	}
}
