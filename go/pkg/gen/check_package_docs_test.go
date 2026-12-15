//ff:func feature=tango type=codegen control=sequence
//ff:what TestCheckPackageDocs — no documents, options count mismatch and a differing package are errors; one package passes
package gen

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestCheckPackageDocs(t *testing.T) {
	if err := checkPackageDocs(nil, nil); err == nil || err.Error() != "gen: package: no documents" {
		t.Errorf("empty: %v", err)
	}
	a := &ast.Document{Path: "a.md", Package: "p"}
	b := &ast.Document{Path: "b.md", Package: "p"}
	if err := checkPackageDocs([]*ast.Document{a, b}, []GenerateOptions{{}}); err == nil || err.Error() != "gen: package: 2 documents but 1 options" {
		t.Errorf("options: %v", err)
	}
	other := &ast.Document{Path: "c.md", Package: "q"}
	if err := checkPackageDocs([]*ast.Document{a, b, other}, make([]GenerateOptions, 3)); err == nil || !strings.Contains(err.Error(), `c.md declares package "q", a.md declares "p"`) {
		t.Errorf("package: %v", err)
	}
	if err := checkPackageDocs([]*ast.Document{a, b}, make([]GenerateOptions, 2)); err != nil {
		t.Errorf("one package rejected: %v", err)
	}
}
