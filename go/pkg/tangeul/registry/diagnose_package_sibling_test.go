//ff:func feature=tango type=validator control=sequence
//ff:what TestDiagnosePackageSibling — a sibling's case is missing for the single-document check and known to the package check
package registry

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/diag"
	"github.com/toulminhq/tangocore/go/pkg/validate"
)

func TestDiagnosePackageSibling(t *testing.T) {
	d, diags := ReadDocument("testdata/shop/order.md")
	if diags != nil {
		t.Fatal(diags)
	}
	single := validate.Diagnose(d).Filter(diag.Error)
	if len(single) != 2 || single[0].Code != diag.CodeMissingCase || single[1].Code != diag.CodeMissingCase {
		t.Fatalf("single document: %v", single)
	}
	if got := DiagnosePackage("testdata/shop"); len(got) != 0 {
		t.Fatalf("package check: %v", got)
	}
}
