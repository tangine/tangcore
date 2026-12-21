//ff:func feature=tangdown type=parser control=sequence
//ff:what TestRenderRuleRoundtrip — round-trip Rules host declarations (with terms, rule arguments, grounds) and reject the removed when form
package en

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangcore/go/pkg/parser"
	"github.com/tangine/tangcore/go/pkg/tangeul"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// TestRenderRuleRoundtrip drives the Rules renderer over host declarations — a
// bare one, one with a with term, a {…} rule argument block and grounds — and
// asserts encode -> render -> re-parse yields the same AST. The removed
// expression rule form is rejected with TGP-020.
func TestRenderRuleRoundtrip(t *testing.T) {
	head := "## tangdown:Subject\n- this document is `demo` of `p`\n\n" +
		"## tangdown:See\n- see `expression` from `tangstd/expression`\n\n" +
		"## tangdown:Definitions\n- `limit` means [\"a\", \"b\"]\n\n"
	src := head + "## tangdown:Rules\n" +
		"- `a` uses `expression`.`IsNotEmpty` with {value: ctx[\"users\"]}\n" +
		"- `b` uses `expression`.`IsIn` with `limit` and {value: ctx[\"x\"], list: [\"a\", \"b\"]}\n" +
		"- `c` uses `expression`.`IsTrue` grounded on `source-body`\n\n" +
		"## tangdown:Cases\n- in case of `x`\n  1. `a` is a general rule\n"

	d, err := ENCodec{}.Encode([]byte(src), "rule.md")
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	rendered, err := doc.Render(d, ENCodec{})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	reparsed, err := parser.ParseSource(string(rendered), d.AST.Path)
	if err != nil {
		t.Fatalf("re-parse failed: %v\n---\n%s", err, rendered)
	}
	if !tangeul.EqualIgnoringLine(d.AST, reparsed) {
		t.Errorf("re-parsed AST differs\n--- rendered ---\n%s", rendered)
	}

	removed := head + "## tangdown:Rules\n- `a` when `x` is empty\n\n## tangdown:Cases\n- in case of `x`\n  1. `a` is a general rule\n"
	_, err = ENCodec{}.Encode([]byte(removed), "rule.md")
	ds, ok := diag.FromError(err)
	if !ok || len(ds) != 1 || ds[0].Code != diag.CodeRemovedForm || !strings.Contains(ds[0].Message, "was removed") {
		t.Fatalf("removed when form: err = %v", err)
	}
}
