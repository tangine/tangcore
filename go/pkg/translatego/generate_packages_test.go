//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what TestGeneratePackages — packages generate in order, an empty one generates nothing, the first failure stops
package translatego

import (
	"path/filepath"
	"testing"

	"github.com/tangine/tangcore/go/pkg/tangeul/registry"
)

func TestGeneratePackages(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, shopTree())
	writeFuncsStubs(t, root, expressionStub)
	shop, bank := filepath.Join(root, "shop"), filepath.Join(root, "bank")
	shopDocs, _ := registry.CheckPackage(shop)
	bankDocs, _ := registry.CheckPackage(bank)
	pkgs := []tangdownPackage{{Dir: "empty"}, {Dir: bank, Docs: bankDocs}, {Dir: shop, Docs: shopDocs}}
	if files, err := generatePackages(pkgs, Options{}); err == nil || files != nil {
		t.Fatalf("no go.mod: files %v, err %v", files, err)
	}
	writeTree(t, root, map[string]string{"go.mod": "module demo\n\ngo 1.25\n"})
	writeFuncsStubs(t, root, expressionStub, ".")
	files, err := generatePackages(pkgs, Options{})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"bank/account.go", "bank/tangdown_helpers.go", "shop/order.go", "shop/payment.go", "shop/tangdown_helpers.go"}
	if len(files) != len(want) {
		t.Fatalf("files = %v", files)
	}
	for i, f := range files {
		if f.Path != filepath.Join(root, filepath.FromSlash(want[i])) {
			t.Errorf("file %d = %q, want %s", i, f.Path, want[i])
		}
	}
}
