//ff:func feature=tangdown type=validator control=sequence
//ff:what TestCheckUsingAliasRefsSpans — check exact alias matching and retain the span of every undeclared reference
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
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
	first, second := errs[0].(diag.List)[0], errs[1].(diag.List)[0]
	if first.Code != diag.CodeUndeclaredAlias || first.Pos != (diagnostic.Pos{File: "alias.md", Line: 2, Col: 9}) || first.End != (diagnostic.Pos{Line: 2, Col: 18}) {
		t.Errorf("first reference: %+v", first)
	}
	if second.Code != diag.CodeUndeclaredAlias || second.Pos != (diagnostic.Pos{File: "alias.md", Line: 7, Col: 12}) || second.End != (diagnostic.Pos{Line: 7, Col: 21}) {
		t.Errorf("second reference: %+v", second)
	}
}
