//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestParseUnreadableLines — B3: unreadable lines, misindented items, malformed headers, '#' text, nested items under leaf statements, and hazardous literals are errors at their line
package parser

import "testing"

// TestParseUnreadableLines covers B3 (I1: unreadable input inside a tangdown
// section is an error, never silently dropped). Lines 1-3 are the Subject
// section; most rows put the offending line at line 7, after a Cases section
// whose case `c` registers node `a` at line 6.
func TestParseUnreadableLines(t *testing.T) {
	const subj = "## tangdown:Subject\n- this document is `t` of `p`\n\n"
	const cases = subj + "## tangdown:Cases\n- in case of `c`\n  1. `a` is a general rule\n"
	const rules = subj + "## tangdown:Rules\n"
	tail := "\n## tangdown:Cases\n- in case of `c`\n  1. `a` is a general rule\n"
	for _, tc := range []parseErrorCase{
		{"l03 star marker", cases + "  * do `f` when `a`\n", 7, "unsupported list marker"},
		{"l04 plus marker", cases + "  + do `f` when `a`\n", 7, "unsupported list marker"},
		{"l05 no space after dash", cases + "  -do `f` when `a`\n", 7, "unsupported list marker"},
		{"dash backtick", cases + "  -`d` is an except rule\n", 7, "unsupported list marker"},
		{"dash dont", cases + "  -don't `a` when `d`\n", 7, "unsupported list marker"},
		{"l06 paren marker", cases + "  1) do `f` when `a`\n", 7, "unsupported list marker"},
		{"l07 plain line", cases + "  do `f` when `a`\n", 7, "not a list item"},
		{"l09 dash tab", cases + "  -\tdo `f` when `a`\n", 7, "unsupported list marker"},
		{"prose paragraph", cases + "\nSome prose.\n", 8, "not a list item"},
		{"thematic break", cases + "\n---\n", 8, "unsupported list marker"},
		{"i04 shallower sibling", cases + " - do `f` when `a`\n", 7, "list item indented 1, but its first sibling is indented 2"},
		{"i12 dedent top", subj + "## tangdown:Cases\n  - in case of `c`\n    1. `a` is a general rule\n- in case of `d`\n", 7, "list item indented 0, but its first sibling is indented 2"},
		{"i13 nested cond shallower", rules + "- `r` when\n    - `x` is empty\n  - and `y` is empty\n" + tail, 7, "list item indented 2, but its first sibling is indented 4"},
		{"h03 no space", cases + "\n##tangdown:Provides\n", 8, "malformed tangdown section header"},
		{"h04 level 3", cases + "\n### tangdown:Provides\n", 8, "malformed tangdown section header"},
		{"h05 level 1", cases + "\n# tangdown:Provides\n", 8, "malformed tangdown section header"},
		{"h06 capital T", cases + "\n## Tangdown:Provides\n", 8, "malformed tangdown section header"},
		{"h07 two spaces", cases + "\n##  tangdown:Provides\n", 8, "malformed tangdown section header"},
		{"empty section name", cases + "\n## tangdown:\n", 8, "malformed tangdown section header"},
		{"h09 hash text", cases + "#2 note\n  - do `f` when `a`\n", 7, "not a heading"},
		{"seven hashes", cases + "####### x\n", 7, "not a heading"},
		{"i06 one-line rule child", rules + "- `r` uses `f`\n  - and `y` is empty\n" + tail, 6, "takes no nested items"},
		{"removed when rule", rules + "- `r` when `x` is empty\n" + tail, 5, "was removed"},
		{"i06b host rule child", rules + "- `r` uses `f`\n  - and `y` is empty\n" + tail, 6, "takes no nested items"},
		{"i07 const child", subj + "## tangdown:Definitions\n- `x` means 1\n  - has `y` as Integer\n" + tail, 6, "takes no nested items"},
		{"field child", subj + "## tangdown:Definitions\n- `x` means\n  - has `y` as Integer\n    - has `z` as Integer\n" + tail, 7, "takes no nested items"},
		{"i09 see child", subj + "## tangdown:See\n- see `x` from `y`\n  - garbage item\n" + tail, 6, "takes no nested items"},
		{"c21 node child", cases + "    - `x` is a general rule\n", 7, "takes no nested items"},
		{"c26 exec child", cases + "\n## tangdown:Provides\n- provides `p`\n  1. do `f` when `c`\n    - do `g` when `c`\n", 11, "takes no nested items"},
		{"required child", cases + "  2. `n` is required\n    - `m` is required\n", 8, "takes no nested items"},
		{"i14 provides unless child", cases + "\n## tangdown:Provides\n- provides `p`\n  1. do `f` unless `c`\n    - check `c`\n", 11, "takes no nested items"},
		{"provides required child", cases + "\n## tangdown:Provides\n- provides `p`\n  1. `n` is required\n    - `m` is required\n", 11, "takes no nested items"},
		{"internal run child", cases + "\n## tangdown:Internal\n- every 1s\n  1. run `c`\n    - check `c`\n", 11, "takes no nested items"},
		{"dash case body item", subj + "## tangdown:Cases\n- in case of `c`\n  - `a` is a general rule\n", 6, "case body item \"`a` is a general rule\" must be a numbered list item"},
		{"dash provides body item", cases + "\n## tangdown:Provides\n- provides `p`\n  - `n` is required\n", 10, "provides body item \"`n` is required\" must be a numbered list item"},
		{"dash internal body item", cases + "\n## tangdown:Internal\n- every 1s\n  - run `c`\n", 10, "internal body item \"run `c`\" must be a numbered list item"},
		{"subheading closes section", cases + "\n### Notes\n- free documentation\n", 0, ""},
	} {
		t.Run(tc.name, func(t *testing.T) { checkParseErrorCase(t, tc) })
	}
}
