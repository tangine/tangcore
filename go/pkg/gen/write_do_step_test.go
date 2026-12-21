//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestWriteDoStep — unconditional plain call, and a conditional once-guarded call returning the do's error
package gen

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestWriteDoStep(t *testing.T) {
	t.Run("unconditional", func(t *testing.T) {
		var w strings.Builder
		writeDoStep(&w, ast.Exec{Kind: ast.DoExec, Func: &ast.Ref{Name: "begin"}}, "", "k")
		want := "\tif err := begin(ctx, nil); err != nil {\n\t\treturn err\n\t}\n"
		if w.String() != want {
			t.Errorf("got %q, want %q", w.String(), want)
		}
	})

	t.Run("conditional once", func(t *testing.T) {
		var w strings.Builder
		e := ast.Exec{Kind: ast.DoExec, Func: &ast.Ref{Alias: "bank", Name: "charge"}, Node: "c", Once: true}
		writeDoStep(&w, e, "cVerdict", "once:s.e#2")
		want := "\tif cVerdict > 0 {\n" +
			"\t\tif !tangdown.OnceDone(ctx, \"once:s.e#2\") {\n" +
			"\t\t\tif err := bank.Charge(ctx, nil); err != nil {\n\t\t\t\treturn err\n\t\t\t}\n" +
			"\t\t\ttangdown.OnceMark(ctx, \"once:s.e#2\")\n\t\t}\n\t}\n"
		if w.String() != want {
			t.Errorf("got %q, want %q", w.String(), want)
		}
	})
}
