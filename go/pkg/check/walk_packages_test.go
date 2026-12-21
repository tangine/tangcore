//ff:func feature=check type=test control=sequence
//ff:what TestWalkPackages — walkPackages splits the TANGDOWN packages into those the walk keeps and those .tgignore excludes
package check

import (
	"path/filepath"
	"testing"
)

// TestWalkPackages leaves orders out of writeCheckTree with .tgignore.
func TestWalkPackages(t *testing.T) {
	root := writeCheckTree(t)
	writeCheckFile(t, filepath.Join(root, ".tgignore"), "/orders\n")
	kept, excluded := walkPackages(root)
	if len(kept) != 2 || len(excluded) != 1 || excluded[0] != filepath.Join(root, "orders") {
		t.Errorf("walkPackages = %q, %q; want two kept and orders excluded", kept, excluded)
	}
}
