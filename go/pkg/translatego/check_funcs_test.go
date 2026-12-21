//ff:func feature=tangdown type=validator control=sequence
//ff:what TestCheckFuncs — no finding for documents without listed-function problems, the joined findings otherwise
package translatego

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/tangeul/registry"
)

func TestCheckFuncs(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, shopTree())
	writeTree(t, root, funcsTree())
	writeFuncsStubs(t, root, expressionStub, ".")
	shop, _ := registry.CheckPackage(filepath.Join(root, "shop"))
	pol, diags := registry.CheckPackage(filepath.Join(root, "pol"))
	if len(diags) != 0 || len(pol) != 1 {
		t.Fatalf("pol: %v %v", pol, diags)
	}
	if err := checkFuncs(nil); err != nil {
		t.Fatalf("no packages: %v", err)
	}
	if err := checkFuncs([]tangdownPackage{{Dir: "shop", Docs: shop}}); err != nil {
		t.Fatalf("shop: %v", err)
	}
	err := checkFuncs([]tangdownPackage{{Dir: "shop", Docs: shop}, {Dir: "pol", Docs: pol}})
	if err == nil || !strings.Contains(err.Error(), "p.md:10: rule `c`.`Gate`: package \"fx/calls\" has no Funcs") {
		t.Fatalf("pol: err = %v", err)
	}
}
