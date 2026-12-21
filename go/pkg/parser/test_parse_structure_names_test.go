//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestParseStructureNames — B8: Subject shape, duplicate sections, empty bodies, ill-formed names, and gate range are parser errors at their line
package parser

import "testing"

// TestParseStructureNames covers B8: problems that used to produce a broken
// .geul (or a misleading or position-less error) are now parser errors with
// the offending line.
func TestParseStructureNames(t *testing.T) {
	const subj = "## tangdown:Subject\n- this document is `t` of `p`\n\n"
	const cases = subj + "## tangdown:Cases\n- in case of `c`\n  1. `a` is a general rule\n"
	for _, tc := range []parseErrorCase{
		{"s04 duplicate rules", subj + "## tangdown:Rules\n- `r` when `x` is empty\n\n## tangdown:Rules\n\n## tangdown:Cases\n- in case of `c`\n", 7, "duplicate tangdown:Rules section (first declared at line 4)"},
		{"s05 duplicate subject", subj + "## tangdown:Subject\n- this document is `u` of `p`\n", 4, "duplicate tangdown:Subject section"},
		{"s06 subject two items", "## tangdown:Subject\n- this document is `t` of `p`\n- this document is `u` of `p`\n", 3, "tangdown:Subject takes exactly one item"},
		{"s07 subject prose item", "## tangdown:Subject\n- this document is `t` of `p`\n- version 2 of the policy\n", 3, "tangdown:Subject takes exactly one item"},
		{"i08 subject child", "## tangdown:Subject\n- this document is `t` of `p`\n  - see `x` from `y`\n", 3, "takes no nested items"},
		{"empty cases section", subj + "## tangdown:Cases\n", 4, "tangdown:Cases requires at least one"},
		{"p02 provides without body", cases + "\n## tangdown:Provides\n- provides `p`\n", 9, "needs at least one nested item"},
		{"p03 every without body", cases + "\n## tangdown:Internal\n- every 30s until `c`\n", 9, "needs at least one nested do statement"},
		{"on without body", cases + "\n## tangdown:Internal\n- on start\n", 9, "needs at least one nested do statement"},
		{"d09 struct without fields", subj + "## tangdown:Definitions\n- `applicant` means\n" + "\n## tangdown:Cases\n- in case of `c`\n", 5, "expected a value or nested 'has `field` as Type' items"},
		{"n04 empty node name", cases + "  2. `` is a counter rule\n", 7, "invalid name \"\": empty name"},
		{"n05b empty case name", cases + "\n- in case of ``\n  1. `z` is a general rule\n", 8, "empty name"},
		{"n06 empty required", cases + "  2. `` is required\n", 7, "empty name"},
		{"n07 empty subject", "## tangdown:Subject\n- this document is `` of `p`\n\n## tangdown:Cases\n- in case of `c`\n", 2, "empty name"},
		{"empty see names", subj + "## tangdown:See\n- see `` from ``\n\n## tangdown:Cases\n- in case of `c`\n", 5, "empty name"},
		{"empty func ref", cases + "\n## tangdown:Provides\n- provides `p`\n  1. do ``.`` when `c`\n", 10, "empty name"},
		{"empty provides required", cases + "\n## tangdown:Provides\n- provides `p`\n  1. `` is required\n", 10, "empty name"},
		{"leading space", cases + "  2. ` b` is a counter rule\n", 7, "leading or trailing whitespace"},
		{"trailing space", cases + "  2. `b ` is a counter rule\n", 7, "leading or trailing whitespace"},
		{"double space", cases + "  2. `b  c` is a counter rule\n", 7, "consecutive spaces"},
		{"tab in name", cases + "  2. `b\tc` is a counter rule\n", 7, "control character"},
		{"nul in name", cases + "  2. `b\x00c` is a counter rule\n", 7, "control character"},
		{"invalid utf8", cases + "  2. `b\xffc` is a counter rule\n", 7, "invalid UTF-8"},
		{"struck empty name is a comment", cases + "  2. ~~`` is a counter rule~~\n", 0, ""},
		{"quoted backticks are not names", subj + "## tangdown:Definitions\n- `x` means \"a `` b\"\n\n## tangdown:Cases\n- in case of `c`\n", 0, ""},
		{"c14 gate over 100", cases + "\n## tangdown:Provides\n- provides `p`\n  1. do `f` when `c` if at least 150% certain\n", 10, "certainty percent 150 is out of range 0..100"},
		{"gate 100 ok", cases + "\n## tangdown:Provides\n- provides `p`\n  1. do `f` when `c` if at least 100% certain\n", 0, ""},
	} {
		t.Run(tc.name, func(t *testing.T) { checkParseErrorCase(t, tc) })
	}
}
