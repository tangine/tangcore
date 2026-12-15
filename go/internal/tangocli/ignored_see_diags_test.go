//ff:func feature=cli type=command control=sequence
//ff:what TestIgnoredSeeDiags — ignoredSeeDiags reports TGV-039 for a See naming an excluded package and nothing for the others
package tangocli

import (
	"path/filepath"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestIgnoredSeeDiags gives a document two Sees, one of an excluded package:
// only that one gives a diagnostic.
func TestIgnoredSeeDiags(t *testing.T) {
	root := t.TempDir()
	d := &ast.Document{Path: filepath.Join(root, "shop", "order.md"), Sees: []ast.See{
		{Alias: "bank", Package: "../bank"},
		{Alias: "pay", Package: "../pay"},
	}}
	excluded := map[string]bool{filepath.Join(root, "bank"): true}
	diags := ignoredSeeDiags([]*ast.Document{d}, excluded)
	if len(diags) != 1 || diags[0].Code != "TGV-039" {
		t.Errorf("ignoredSeeDiags = %v, want one TGV-039", diags)
	}
}
