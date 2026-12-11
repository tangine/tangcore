//ff:func feature=cli type=command control=sequence
//ff:what TestCheckDirIgnored — checkDir leaves out the packages .tgignore excludes and checks the rest
package tangocli

import (
	"path/filepath"
	"testing"
)

// TestCheckDirIgnored gives writeCheckTree a .tgignore of `/orders` and
// `nested/`: both erroneous packages are excluded, so checkDir yields
// nothing; billing is still checked (and clean).
func TestCheckDirIgnored(t *testing.T) {
	root := writeCheckTree(t)
	writeCheckFile(t, filepath.Join(root, ".tgignore"), "/orders\nnested/\n")
	if diags := checkDir(root); len(diags) != 0 {
		t.Errorf("checkDir with .tgignore = %v, want nothing", diags)
	}
}
