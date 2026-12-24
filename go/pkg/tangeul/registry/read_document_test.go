//ff:func feature=tangdown type=util control=sequence
//ff:what TestReadDocument — a readable document's AST, a parse error's diagnostics, else one TGV-032
package registry

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestReadDocument(t *testing.T) {
	d, diags := ReadDocument("testdata/shop/pay.md")
	if d == nil || d.Subject != "pay" || diags != nil {
		t.Fatalf("readable: %+v, %v", d, diags)
	}
	d, diags = ReadDocument("testdata/parseerr/x.md")
	if d != nil || len(diags) == 0 || diags[0].Code == diag.CodePackageLoad {
		t.Fatalf("parse error: %+v, %v", d, diags)
	}
	d, diags = ReadDocument("testdata/none.md")
	if d != nil || len(diags) != 1 || diags[0].Code != diag.CodePackageLoad || diags[0].File != "testdata/none.md" {
		t.Fatalf("missing: %+v, %v", d, diags)
	}
}
