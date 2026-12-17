//ff:func feature=tango type=validator control=sequence
//ff:what TestValidationErrs — a clean document has no violation; violations come back in check order
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestValidationErrs(t *testing.T) {
	clean := &ast.Document{Path: "v.md", Package: "p", Subject: "v", Cases: []ast.Case{{Name: "c", Line: 2, Nodes: []ast.Node{{Name: "ok"}}}}}
	if errs := validationErrs(clean, nil); len(errs) != 0 {
		t.Fatalf("clean document: %v", errs)
	}
	bad := &ast.Document{Path: "v.md", Package: "p", Subject: "v",
		Sees:  []ast.See{{Alias: "a b", Package: "x/ab", Line: 1}},
		Cases: []ast.Case{{Name: "c", Line: 2, Nodes: []ast.Node{{Name: "ok"}}}, {Name: "c", Line: 3, Nodes: []ast.Node{{Name: "ok"}}}},
	}
	errs := validationErrs(bad, nil)
	if len(errs) != 2 || errs[0].(diag.Diagnostic).Code != diag.CodeDuplicateName || errs[1].(diag.Diagnostic).Code != diag.CodeAliasIdent {
		t.Fatalf("violations = %v", errs)
	}
}
