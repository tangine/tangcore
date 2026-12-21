//ff:func feature=tangdown type=util control=sequence
//ff:what TestTangdownImports — TANGDOWN-package aliases resolve to module import paths, Go aliases are left out, unreadable or module-less directories fail
package registry

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestTangdownImports(t *testing.T) {
	d, diags := ReadDocument("testdata/shop/order.md")
	if diags != nil {
		t.Fatal(diags)
	}
	const base = "github.com/tangine/tangcore/go/pkg/tangeul/registry/testdata/"
	got, err := TangdownImports(d)
	want := map[string]string{"adm": base + "admin", "log": base + "shop/log"}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, %v", got, err)
	}

	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "lib", "l.md"), "## tangdown:Subject\n")
	if err := os.Mkdir(filepath.Join(root, "locked"), 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(root, "locked"), 0o755) })
	doc := &ast.Document{Path: filepath.Join(root, "a.md"), Sees: []ast.See{{Alias: "l", Package: "lib"}}}
	if _, err := TangdownImports(doc); err == nil {
		t.Fatal("a TANGDOWN package outside any Go module must be an error")
	}
	doc.Sees[0].Package = "locked"
	if _, err := TangdownImports(doc); err == nil {
		t.Fatal("an unreadable directory must be an error")
	}
	withRemovedCwd(t)
	if _, err := TangdownImports(&ast.Document{Path: "a.md"}); err == nil {
		t.Fatal("an unresolvable document directory must be an error")
	}
}
