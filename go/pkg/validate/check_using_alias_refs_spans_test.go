//ff:func feature=tango type=validator control=sequence
//ff:what TestCheckUsingAliasRefsSpans — check exact alias matching and retain the span of every undeclared reference
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestCheckUsingAliasRefsSpans(t *testing.T) {
	doc := &ast.Document{
		Path: "alias.md",
		Sees: []ast.See{{Alias: "std"}},
		Rules: []ast.InlineRule{
			{Name: "declared", Using: &ast.Ref{Alias: "std", Name: "ok"}},
			{Name: "first", Using: &ast.Ref{Alias: "Std", Name: "bad", Span: ast.Span{Line: 2, Col: 9, EndLine: 2, EndCol: 18}}},
		},
		Cases: []ast.Case{{Name: "case", Nodes: []ast.Node{{Name: "second", Using: &ast.Ref{Alias: "Std", Name: "bad", Span: ast.Span{Line: 7, Col: 12, EndLine: 7, EndCol: 21}}}}}},
	}
	errs := checkUsingAliasRefs(doc)
	if len(errs) != 2 {
		t.Fatalf("expected both references to Std, got %v", errs)
	}
	first, second := errs[0].(diag.Diagnostic), errs[1].(diag.Diagnostic)
	if first.Code != diag.CodeUndeclaredAlias || first.Pos != (diag.Pos{Line: 2, Col: 9}) || first.End != (diag.Pos{Line: 2, Col: 18}) {
		t.Errorf("first reference: %+v", first)
	}
	if second.Code != diag.CodeUndeclaredAlias || second.Pos != (diag.Pos{Line: 7, Col: 12}) || second.End != (diag.Pos{Line: 7, Col: 21}) {
		t.Errorf("second reference: %+v", second)
	}
}
