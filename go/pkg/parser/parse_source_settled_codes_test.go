//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestParseSourceSettledCodes — whole documents draw the codes DIAGNOSTICS.ko.md settles: text left over, bare blocks, rule ownership, certainty percent, literal
package parser

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestParseSourceSettledCodes(t *testing.T) {
	const head = "## tangdown:Subject\n- this document is `d` of `p`\n\n"
	const see = "## tangdown:See\n- see `f` from `app/f`\n\n"
	const rules = "## tangdown:Rules\n- `r` uses `f`.`R`\n\n"
	const cases = "## tangdown:Cases\n- in case of `C`\n  1. `r` is a general rule\n"
	do := func(s string) string {
		return head + see + rules + cases + "\n## tangdown:Provides\n- provides `e`\n  1. " + s + "\n"
	}
	docs := []struct{ src, want string }{
		{head + "## tangdown:See\n- see `f` from `app/f` extra\n\n" + rules + cases, diag.CodeTrailingText},
		{head + see + "## tangdown:Rules\n- `r` uses `f`.`R` extra\n\n" + cases, diag.CodeTrailingText},
		{head + see + "## tangdown:Rules\n- `r` checking `C`\n\n" + cases, diag.CodeOwnership},
		{head + see + "## tangdown:Definitions\n- `x` reads `JSON list` from \"./x.json\" extra\n\n" + rules + cases, diag.CodeTrailingText},
		{head + see + "## tangdown:Definitions\n- `x` means a\x01b as `T`\n\n" + rules + cases, diag.CodeLiteral},
		{head + "## tangdown:See\n- see `f` frm `app/f`\n\n" + rules + cases, diag.CodeSyntax},
		{head + see + "## tangdown:Rules\n- `r` usez `f`.`R`\n\n" + cases, diag.CodeUnknownStatement},
		{head + see + "## tangdown:Definitions\n- `x` meanz 1\n\n" + rules + cases, diag.CodeUnknownStatement},
		{do("do `f`.`G` once {a: 1}"), diag.CodeArgBlock},
		{do("do `f`.`G` with {a: 1} {b: 2}"), diag.CodeArgBlock},
		{do("do `f`.`G` when `C` if at least 7.5% certain"), diag.CodeNumber},
	}
	for _, d := range docs {
		_, err := ParseSource(d.src, "t.md")
		if l, _ := diag.FromError(err); len(l) != 1 || l[0].Code != d.want {
			t.Errorf("%q: got %v, want one %s", d.src[len(head):], err, d.want)
		}
	}
}
