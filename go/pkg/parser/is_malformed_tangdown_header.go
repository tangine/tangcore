//ff:func feature=tangdown type=parser control=sequence
//ff:what isMalformedTangdownHeader — detect a '#' line that looks like a tangdown section header but is not `## tangdown:<Name>`
package parser

import "strings"

// isMalformedTangdownHeader reports whether line starts with '#' and, after the
// '#' run and blanks, reads "tangdown:" in any letter case — e.g. "##tangdown:X",
// "### tangdown:X", "# tangdown:X", "## Tangdown:X", "##  tangdown:X" or "## tangdown:" with
// no name — while tangdownSectionName rejects it. Such a line was meant as a
// section header; silently treating it as prose would drop the section.
func isMalformedTangdownHeader(line string) bool {
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, "#") {
		return false
	}
	if _, ok := tangdownSectionName(line); ok {
		return false
	}
	rest := strings.ToLower(strings.TrimLeft(strings.TrimLeft(trimmed, "#"), " \t"))
	if !strings.HasPrefix(rest, "tangdown") {
		return false
	}
	return strings.HasPrefix(strings.TrimLeft(rest[len("tangdown"):], " \t"), ":")
}
