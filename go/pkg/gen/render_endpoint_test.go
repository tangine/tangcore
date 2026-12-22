//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestRenderEndpoint — renderEndpoint writes an exported do func running requires and do statements in written order
package gen

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestRenderEndpoint(t *testing.T) {
	t.Run("empty endpoint is a do func returning nil", func(t *testing.T) {
		var w strings.Builder
		renderEndpoint(&w, "s", ast.Endpoint{Name: "empty endpoint"})
		want := "// Tangdown provides \"empty endpoint\"\nfunc EmptyEndpoint(ctx tangine.Context, backing tangine.Backing) error {\n\treturn nil\n}\n\n"
		if got := w.String(); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("requires and dos interleave by line", func(t *testing.T) {
		var w strings.Builder
		ep := ast.Endpoint{
			Name:     "pay",
			Requires: []ast.Require{{Field: "amount", Line: 2}, {Field: "card", Line: 4}},
			Execs: []ast.Exec{
				{Kind: ast.DoExec, Func: &ast.Ref{Alias: "bank", Name: "charge"}, Node: "can pay", Once: true, Line: 3},
				{Kind: ast.DoExec, Func: &ast.Ref{Alias: "error", Name: "Response"}, Node: "can pay", Unless: true, Line: 5},
			},
		}
		renderEndpoint(&w, "shop", ep)
		want := "// Tangdown provides \"pay\"\nfunc Pay(ctx tangine.Context, backing tangine.Backing) error {\n" +
			"\tif err := tangdown.Required(ctx, \"amount\"); err != nil {\n\t\treturn err\n\t}\n" +
			"\tcanPayVerdict, _, err := tangdownCaseVerdict(canPayGraph, ctx)\n\tif err != nil {\n\t\treturn err\n\t}\n" +
			"\tif canPayVerdict > 0 {\n" +
			"\t\tif !tangdown.OnceDone(ctx, \"once:shop.pay#0\") {\n" +
			"\t\t\tif err := bank.Charge(ctx, nil); err != nil {\n\t\t\t\treturn err\n\t\t\t}\n" +
			"\t\t\ttangdown.OnceMark(ctx, \"once:shop.pay#0\")\n\t\t}\n\t}\n" +
			"\tif err := tangdown.Required(ctx, \"card\"); err != nil {\n\t\treturn err\n\t}\n" +
			"\tif canPayVerdict <= 0 {\n" +
			"\t\tif err := errorpkg.Response(ctx, nil); err != nil {\n\t\t\treturn err\n\t\t}\n\t}\n" +
			"\treturn nil\n}\n\n"
		if got := w.String(); got != want {
			t.Errorf("got:\n%s\nwant:\n%s", got, want)
		}
	})
}
