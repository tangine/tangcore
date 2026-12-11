//ff:func feature=cli type=command control=sequence
//ff:what TestCheckDocument — checkDocument refuses a non-document path, returns the read diagnostics of an unreadable document and checks a readable one
package tangocli

import (
	"path/filepath"
	"testing"
)

// TestCheckDocument covers checkDocument's three outcomes: a .txt path is an
// error, a missing .md gives read diagnostics and no document, and a clean
// .md gives its document and no diagnostic.
func TestCheckDocument(t *testing.T) {
	if _, _, err := checkDocument("notes.txt"); err == nil {
		t.Error("notes.txt: err = nil, want not a TANGO document file")
	}
	d, diags, err := checkDocument(filepath.Join(t.TempDir(), "none.md"))
	if err != nil || d != nil || len(diags) == 0 {
		t.Errorf("missing .md = %v, %v, %v; want nil document and read diagnostics", d, diags, err)
	}
	root := writeCheckTree(t)
	d, diags, err = checkDocument(filepath.Join(root, "billing", "pay.md"))
	if err != nil || d == nil || len(diags) != 0 {
		t.Errorf("billing/pay.md = %v, %v, %v; want the document and no diagnostic", d, diags, err)
	}
}
