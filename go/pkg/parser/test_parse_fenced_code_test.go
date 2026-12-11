//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestParseFencedCode — `## tango:` headers and items inside fenced code blocks are documentation; a fence inside a tango section is an error
package parser

import "testing"

// TestParseFencedCode covers the fenced-code rule: a fence (``` or ~~~) is
// code text in Markdown, so a `## tango:` example inside it opens no section,
// while a fence sitting inside a real tango section is unreadable input.
func TestParseFencedCode(t *testing.T) {
	const real = "## tango:Subject\n- this document is `t` of `p`\n\n## tango:Cases\n- in case of `c`\n  1. `a` is a general rule\n"
	const example = "```markdown\n## tango:Subject\n- this document is `x` of `p`\n## tango:Rules\n- `r` when\n```\n"
	for _, tc := range []parseErrorCase{
		{"example after sections", real + "\n## Example\n\n" + example, 0, ""},
		{"tilde fence", real + "\n## Example\n~~~~\n## tango:Subject\n~~~\n## tango:Provides\n~~~~\n", 0, ""},
		{"only fenced sections", "# Doc\n\n" + example, 1, "tango:Subject section is required"},
		{"unclosed fence runs to EOF", real + "\n## Example\n```\n## tango:Subject\n", 0, ""},
		{"fence inside a section", real + "```\n- `b` is a counter rule\n```\n", 7, "fenced code block inside a tango section"},
		{"inline code is not a fence", real + "\n```x``` text\n", 8, "not a list item"},
	} {
		t.Run(tc.name, func(t *testing.T) { checkParseErrorCase(t, tc) })
	}
}
