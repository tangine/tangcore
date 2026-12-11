//ff:func feature=cli type=command control=sequence
//ff:what TestGenDiags — genDiags checks a directory, the package of a .md and a .geul document
package tangocli

import (
	"path/filepath"
	"testing"
)

// TestGenDiags covers genDiags's three cases on writeCheckTree: the tree as a
// directory (its errors), orders/b.md (the orders package's TGV-030) and a
// missing .geul (read diagnostics, no document).
func TestGenDiags(t *testing.T) {
	root := writeCheckTree(t)
	if _, diags, err := genDiags(root, true); err != nil || len(diags) != 2 {
		t.Errorf("directory = %v, %v; want two diagnostics", diags, err)
	}
	if _, diags, err := genDiags(filepath.Join(root, "orders", "b.md"), false); err != nil || len(diags) != 1 || diags[0].Code != "TGV-030" {
		t.Errorf("orders/b.md = %v, %v; want TGV-030", diags, err)
	}
	if d, diags, err := genDiags(filepath.Join(root, "none.geul"), false); err != nil || d != nil || len(diags) == 0 {
		t.Errorf("missing .geul = %v, %v, %v; want read diagnostics", d, diags, err)
	}
}
