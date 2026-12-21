//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestGenerateOptions — each document gets the loaders and the registry's TANGDOWN-package imports; an unresolvable import path is an error
package translatego

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/tangeul/registry"
)

func TestGenerateOptions(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, shopTree())
	docs, diags := registry.CheckPackage(filepath.Join(root, "shop"))
	if len(diags) != 0 || len(docs) != 2 {
		t.Fatalf("shop: %v %v", docs, diags)
	}
	if got, err := generateOptions(docs, Options{}); err == nil || got != nil {
		t.Fatalf("no go.mod: got %v, err %v, want an error", got, err)
	}
	writeTree(t, root, map[string]string{"go.mod": "module demo\n\ngo 1.25\n"})
	got, err := generateOptions(docs, Options{})
	if err != nil || len(got) != 2 {
		t.Fatalf("got %v, err %v", got, err)
	}
	if want := map[string]string{"bank": "demo/bank"}; !reflect.DeepEqual(got[0].Imports, want) {
		t.Errorf("order.md imports = %v, want %v", got[0].Imports, want)
	}
	if want := map[string]string{"bank": "demo/bank"}; !reflect.DeepEqual(got[1].Imports, want) {
		t.Errorf("payment.md imports = %v, want %v", got[1].Imports, want)
	}
}
