//ff:func feature=check type=test control=iteration dimension=1
//ff:what TestCheckDir — checkDir runs the package check in every TANGDOWN package under a directory, nested ones included, and skips the rest
package check

import (
	"path/filepath"
	"testing"
)

// TestCheckDir checks the tree of writeCheckTree: package orders gives its
// package-rule TGV-030, the nested package refunds its TGV-002, the clean
// package billing and the directories without TANGDOWN documents nothing; the
// clean package's documents get the Funcs check (no error here). A directory
// without TANGDOWN documents gives nothing at all.
func TestCheckDir(t *testing.T) {
	root := writeCheckTree(t)
	diags := checkDir(root)
	got := map[string]string{}
	for _, d := range diags {
		rel, _ := filepath.Rel(root, d.File)
		got[rel] = d.Code
	}
	want := map[string]string{
		filepath.Join("orders", "b.md"):                       "TGV-030",
		filepath.Join("billing", "nested", "refunds", "r.md"): "TGV-002",
	}
	if len(got) != len(want) || got[filepath.Join("orders", "b.md")] != "TGV-030" || got[filepath.Join("billing", "nested", "refunds", "r.md")] != "TGV-002" {
		t.Errorf("diagnostics = %v, want %v", diags, want)
	}

	if diags := checkDir(filepath.Join(root, "notes")); len(diags) != 0 {
		t.Errorf("notes: %v, want nothing", diags)
	}
}
