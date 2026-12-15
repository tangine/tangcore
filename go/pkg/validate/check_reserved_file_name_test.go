//ff:func feature=tango type=validator control=sequence
//ff:what TestCheckReservedFileName — a document file whose Go file name is reserved is TGV-038; no path or an ordinary name is clean
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestCheckReservedFileName(t *testing.T) {
	if errs := checkReservedFileName(&ast.Document{}); errs != nil {
		t.Errorf("no path: %v", errs)
	}
	if errs := checkReservedFileName(&ast.Document{Path: "shop/주문.md"}); errs != nil {
		t.Errorf("ordinary: %v", errs)
	}
	errs := checkReservedFileName(&ast.Document{Path: "shop/tango_helpers.geul"})
	if len(errs) != 1 || errs[0].(diag.Diagnostic).Code != diag.CodeReservedFileName {
		t.Fatalf("helper name: %v", errs)
	}
	if goFileName("a/b/x.y.md") != "x.y.go" {
		t.Errorf("goFileName = %q", goFileName("a/b/x.y.md"))
	}
}
