//ff:func feature=cli type=command control=sequence
//ff:what TestPackageDirs — packageDirs lists the TANGO package directories the walk keeps
package tangocli

import (
	"path/filepath"
	"testing"
)

// TestPackageDirs checks writeCheckTree's three packages with orders left
// out by .tgignore.
func TestPackageDirs(t *testing.T) {
	root := writeCheckTree(t)
	writeCheckFile(t, filepath.Join(root, ".tgignore"), "/orders\n")
	got := packageDirs(root)
	if len(got) != 2 {
		t.Errorf("packageDirs = %q, want billing and billing/nested/refunds", got)
	}
}
