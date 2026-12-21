//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestParsePositions — ParseSource fills every statement position and sub-element span with exact byte columns
package parser

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestParsePositions parses a document covering every statement kind — the
// subject, a See, const and struct definitions (a nested field), a rule with
// a multibyte name and rule arguments, a case with ordered children
// (require, nodes, a checking node, both attack forms, a supersede chain and
// a supersede), an endpoint whose do has an alias-qualified function, nested
// object/array arguments, an output block and an alias-qualified condition,
// an unconditional do, and an internal trigger whose condition is a
// multibyte case name — and checks each position against the byte columns
// of its text in the source (tokenSpan): statements cover their text after
// the list marker, sub-elements their token as written.
func TestParsePositions(t *testing.T) {
	src := "# Pos\n\n" +
		"## tangdown:Subject\n- this document is `pos` of `pkg`\n\n" +
		"## tangdown:See\n- see `bank` from `../bank`\n\n" +
		"## tangdown:Definitions\n- `limit` means 650 as `credit`.`Threshold`\n- `user` means\n  - has `id` as string\n\n" +
		"## tangdown:Rules\n- `큰 금액` uses `expression`.`IsGreaterThan` with {value: ctx[\"amount\"], target: 100}\n\n" +
		"## tangdown:Cases\n- in case of `한글 사안`\n" +
		"  1. `amount` is required\n" +
		"  2. `큰 금액` is a general rule\n" +
		"  3. `small` is a counter rule checking `bank`.`solvent`\n" +
		"  4. don't `큰 금액` when `small`\n" +
		"  5. `small` attacks `큰 금액` with force 0.5\n" +
		"  6. supersede in order: `a` > `b` > `c`\n" +
		"  7. `a` supersedes `b`\n\n" +
		"## tangdown:Provides\n- provides `pay`\n" +
		"  1. `amount` is required\n" +
		"  2. do `bank`.`charge` once with {to: ctx[\"user\"][\"id\"], meta: {tags: [\"x\", 1], ok: true}, n: null} into {receipt: ctx[\"r\"]} when `bank`.`solvent`\n" +
		"  3. do `log`\n\n" +
		"## tangdown:Internal\n- every 1h\n  1. do `tick` when `한글 사안`\n"
	doc, err := ParseSource(src, "pos.md")
	if err != nil {
		t.Fatal(err)
	}
	sp := func(line int, tok string) ast.Span { return tokenSpan(t, src, line, "", tok) }
	c, ep, do := doc.Cases[0], doc.Provides[0], doc.Provides[0].Execs[0]
	meta := do.Args[1]
	tags := meta.Items[0]
	sup := c.Supersedes[1]
	for i, tt := range []struct{ got, want ast.Span }{
		{doc.SubjectSpan, sp(4, "this document is `pos` of `pkg`")},
		{doc.SubjectNameSpan, sp(4, "`pos`")},
		{doc.PackageSpan, sp(4, "`pkg`")},
		{stmtSpanOf(doc.Sees[0].Line, doc.Sees[0].Col, doc.Sees[0].EndLine, doc.Sees[0].EndCol), sp(7, "see `bank` from `../bank`")},
		{doc.Sees[0].AliasSpan, sp(7, "`bank`")},
		{doc.Sees[0].PackageSpan, sp(7, "`../bank`")},
		{stmtSpanOf(doc.Defs[0].Line, doc.Defs[0].Col, doc.Defs[0].EndLine, doc.Defs[0].EndCol), sp(10, "`limit` means 650 as `credit`.`Threshold`")},
		{doc.Defs[0].NameSpan, sp(10, "`limit`")},
		{doc.Defs[0].SpecRef.Span, sp(10, "`credit`.`Threshold`")},
		{stmtSpanOf(doc.Defs[1].Line, doc.Defs[1].Col, doc.Defs[1].EndLine, doc.Defs[1].EndCol), sp(11, "`user` means")},
		{stmtSpanOf(doc.Defs[1].Fields[0].Line, doc.Defs[1].Fields[0].Col, doc.Defs[1].Fields[0].EndLine, doc.Defs[1].Fields[0].EndCol), sp(12, "has `id` as string")},
		{doc.Defs[1].Fields[0].NameSpan, sp(12, "`id`")},
		{doc.Rules[0].NameSpan, sp(15, "`큰 금액`")},
		{doc.Rules[0].Using.Span, sp(15, "`expression`.`IsGreaterThan`")},
		{doc.Rules[0].Args[0].NameSpan, sp(15, "value")},
		{doc.Rules[0].Args[0].ValueSpan, sp(15, "ctx[\"amount\"]")},
		{doc.Rules[0].Args[1].ValueSpan, sp(15, "100")},
		{stmtSpanOf(c.Line, c.Col, c.EndLine, c.EndCol), sp(18, "in case of `한글 사안`")},
		{c.NameSpan, sp(18, "`한글 사안`")},
		{stmtSpanOf(c.Requires[0].Line, c.Requires[0].Col, c.Requires[0].EndLine, c.Requires[0].EndCol), sp(19, "`amount` is required")},
		{c.Requires[0].FieldSpan, sp(19, "`amount`")},
		{stmtSpanOf(c.Nodes[0].Line, c.Nodes[0].Col, c.Nodes[0].EndLine, c.Nodes[0].EndCol), sp(20, "`큰 금액` is a general rule")},
		{c.Nodes[1].NameSpan, sp(21, "`small`")},
		{c.Nodes[1].Checking.Span, sp(21, "`bank`.`solvent`")},
		{stmtSpanOf(c.Attacks[0].Line, c.Attacks[0].Col, c.Attacks[0].EndLine, c.Attacks[0].EndCol), sp(22, "don't `큰 금액` when `small`")},
		{c.Attacks[0].TargetSpan, sp(22, "`큰 금액`")},
		{c.Attacks[0].AttackerSpan, sp(22, "`small`")},
		{c.Attacks[1].AttackerSpan, sp(23, "`small`")},
		{c.Attacks[1].TargetSpan, sp(23, "`큰 금액`")},
		{stmtSpanOf(sup.Line, sup.Col, sup.EndLine, sup.EndCol), sp(24, "supersede in order: `a` > `b` > `c`")},
		{sup.SupersederSpan, sp(24, "`a`")},
		{sup.SupersededSpan, sp(24, "`c`")},
		{c.Supersedes[3].SupersederSpan, sp(25, "`a`")},
		{c.Supersedes[3].SupersededSpan, sp(25, "`b`")},
		{ep.NameSpan, sp(28, "`pay`")},
		{ep.Requires[0].FieldSpan, sp(29, "`amount`")},
		{stmtSpanOf(do.Line, do.Col, do.EndLine, do.EndCol), sp(30, "do `bank`.`charge` once with {to: ctx[\"user\"][\"id\"], meta: {tags: [\"x\", 1], ok: true}, n: null} into {receipt: ctx[\"r\"]} when `bank`.`solvent`")},
		{do.Func.Span, sp(30, "`bank`.`charge`")},
		{do.Args[0].NameSpan, sp(30, "to")},
		{do.Args[0].ValueSpan, sp(30, "ctx[\"user\"][\"id\"]")},
		{meta.NameSpan, sp(30, "meta")},
		{meta.ValueSpan, sp(30, "{tags: [\"x\", 1], ok: true}")},
		{tags.NameSpan, sp(30, "tags")},
		{tags.ValueSpan, sp(30, "[\"x\", 1]")},
		{tags.Items[0].NameSpan, ast.Span{}},
		{tags.Items[0].ValueSpan, sp(30, "\"x\"")},
		{tags.Items[1].ValueSpan, tokenSpan(t, src, 30, ", ", "1")},
		{meta.Items[1].ValueSpan, sp(30, "true")},
		{do.Args[2].NameSpan, tokenSpan(t, src, 30, ", ", "n")},
		{do.Args[2].ValueSpan, sp(30, "null")},
		{do.Outputs[0].NameSpan, sp(30, "receipt")},
		{do.Outputs[0].KeySpan, sp(30, "ctx[\"r\"]")},
		{do.CondSpan, sp(30, "`bank`.`solvent`")},
		{ep.Execs[1].Func.Span, sp(31, "`log`")},
		{ep.Execs[1].CondSpan, ast.Span{}},
		{stmtSpanOf(doc.Internals[0].Line, doc.Internals[0].Col, doc.Internals[0].EndLine, doc.Internals[0].EndCol), sp(34, "every 1h")},
		{doc.Internals[0].Execs[0].CondSpan, sp(35, "`한글 사안`")},
	} {
		if tt.got != tt.want {
			t.Errorf("#%d: span %+v, want %+v", i, tt.got, tt.want)
		}
	}
}
