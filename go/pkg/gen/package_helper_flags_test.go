//ff:func feature=tango type=codegen control=sequence
//ff:what TestPackageHelperFlags — the helper flags of several documents are the union of what their cases and until clauses need
package gen

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestPackageHelperFlags(t *testing.T) {
	if f := packageHelperFlags(nil); f != (genFlags{}) {
		t.Errorf("no documents: %+v", f)
	}
	rules := &ast.Document{Rules: []ast.InlineRule{{Name: "r", Using: &ast.Ref{Alias: "a", Name: "F"}}}}
	until := &ast.Document{Internals: []ast.Internal{{Kind: ast.OnEvent, Until: "done"}}}
	f := packageHelperFlags([]*ast.Document{rules, until})
	if f != (genFlags{NeedsCaseHelper: true}) {
		t.Errorf("union: %+v", f)
	}
	cases := &ast.Document{Cases: []ast.Case{{Name: "c"}}}
	if f := packageHelperFlags([]*ast.Document{cases}); !f.NeedsCaseHelper {
		t.Errorf("cases only: %+v", f)
	}
}
