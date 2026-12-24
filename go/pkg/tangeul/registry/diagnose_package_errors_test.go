//ff:func feature=tangdown type=validator control=sequence
//ff:what TestDiagnosePackageErrors — an unresolvable directory, an unreadable directory and an unreadable referenced directory are TGV-032
package registry

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestDiagnosePackageErrors(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "app", "a.md"), "## tangdown:Subject\n- this document is `a` of `app`\n\n## tangdown:See\n- see `l` from `../locked`\n\n## tangdown:Cases\n- in case of `x`\n  1. `r` is a general rule checking `l`.`y`\n")
	locked := filepath.Join(root, "locked")
	if err := os.Mkdir(locked, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })

	got := DiagnosePackage(filepath.Join(root, "app"))
	if len(got) != 1 || got[0].Code != diag.CodePackageLoad || got[0].Pos.Line != 5 {
		t.Fatalf("unreadable referenced directory: %v", got)
	}
	got = DiagnosePackage(locked)
	if len(got) != 1 || got[0].Code != diag.CodePackageLoad || got[0].File != locked {
		t.Fatalf("unreadable directory: %v", got)
	}
	withRemovedCwd(t)
	got = DiagnosePackage("relative")
	if len(got) != 1 || got[0].Code != diag.CodePackageLoad || got[0].File != "relative" {
		t.Fatalf("unresolvable directory: %v", got)
	}
}
