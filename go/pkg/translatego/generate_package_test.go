//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what TestGeneratePackage — a package's files are named after its documents plus tangdown_helpers.go; import and generation failures carry the directory
package translatego

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/registry"
)

func TestGeneratePackage(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, shopTree())
	writeFuncsStubs(t, root, expressionStub)
	shop := filepath.Join(root, "shop")
	docs, diags := registry.CheckPackage(shop)
	if len(diags) != 0 {
		t.Fatal(diags)
	}
	p := tangdownPackage{Dir: shop, Docs: docs}
	if files, err := generatePackage(p, Options{}); err == nil || files != nil || !strings.HasPrefix(err.Error(), "translatego: "+shop+": ") {
		t.Fatalf("no go.mod: files %v, err %v", files, err)
	}
	mixed := tangdownPackage{Dir: "mixed", Docs: []*ast.Document{
		{Path: "mixed/a.md", Package: "a", Subject: "a"},
		{Path: "mixed/b.md", Package: "b", Subject: "b"},
	}}
	if files, err := generatePackage(mixed, Options{}); err == nil || files != nil || !strings.HasPrefix(err.Error(), "translatego: mixed: gen: package: ") {
		t.Fatalf("two packages: files %v, err %v", files, err)
	}
	writeTree(t, root, map[string]string{"go.mod": "module demo\n\ngo 1.25\n"})
	writeFuncsStubs(t, root, expressionStub, ".")
	files, err := generatePackage(p, Options{})
	if err != nil || len(files) != 3 {
		t.Fatalf("files %v, err %v", files, err)
	}
	want := []string{filepath.Join(shop, "order.go"), filepath.Join(shop, "payment.go"), filepath.Join(shop, "tangdown_helpers.go")}
	for i, f := range files {
		if f.Path != want[i] || !strings.Contains(f.Source, "package shop\n") {
			t.Errorf("file %d: path %q (want %q), source:\n%s", i, f.Path, want[i], f.Source)
		}
	}
	if !strings.Contains(files[0].Source, `"demo/bank"`) {
		t.Errorf("order.go does not import demo/bank:\n%s", files[0].Source)
	}
}
