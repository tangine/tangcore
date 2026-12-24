//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what TestCheckPackage — CheckPackage returns the documents read with the diagnostics, and none for an unreadable or unresolvable directory
package registry

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestCheckPackage(t *testing.T) {
	docs, diags := CheckPackage("testdata/shop")
	if len(diags) != 0 || len(docs) != 2 || docs[0].Path != "testdata/shop/order.md" || docs[1].Path != "testdata/shop/pay.md" || docs[1].Package != "shop" {
		t.Fatalf("shop: docs=%v diags=%v", docs, diags)
	}
	docs, diags = CheckPackage("testdata/parseerr")
	if len(diags) != 1 || diags[0].Code != diag.CodeRequiredSection {
		t.Fatalf("parseerr: diags=%v", diags)
	}
	for _, d := range docs {
		if d.Path == "testdata/parseerr/x.md" {
			t.Fatalf("parseerr: the document that does not parse is returned: %v", docs)
		}
	}
	locked := filepath.Join(t.TempDir(), "locked")
	if err := os.Mkdir(locked, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	docs, diags = CheckPackage(locked)
	if docs != nil || len(diags) != 1 || diags[0].Code != diag.CodePackageLoad || diags[0].File != locked {
		t.Fatalf("unreadable directory: docs=%v diags=%v", docs, diags)
	}
	withRemovedCwd(t)
	docs, diags = CheckPackage("relative")
	if docs != nil || len(diags) != 1 || diags[0].Code != diag.CodePackageLoad || diags[0].File != "relative" {
		t.Fatalf("unresolvable directory: docs=%v diags=%v", docs, diags)
	}
}
