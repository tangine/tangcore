//ff:func feature=tangdown type=parser control=sequence
//ff:what malformedHeader — report whether a line looks like a tangdown section header but is not `## tangdown:<Name>`
package scan

import "strings"

// malformedHeader reports whether text is meant as a tangdown section header but
// is not the exact `## tangdown:<Name>` form: `##tangdown:`, `### tangdown:`, `# tangdown:`,
// `## Tangdown:`, `##  tangdown:`, or `## tangdown:` with an empty name. The test strips
// the leading `#` run and blanks and checks for a case-insensitive `tangdown:`.
func malformedHeader(text string) bool {
	trimmed := strings.TrimSpace(text)
	if !strings.HasPrefix(trimmed, "#") {
		return false
	}
	rest := strings.TrimLeft(strings.TrimLeft(trimmed, "#"), " \t")
	if !strings.HasPrefix(strings.ToLower(rest), "tangdown") {
		return false
	}
	after := strings.TrimLeft(rest[len("tangdown"):], " \t")
	if !strings.HasPrefix(after, ":") {
		return false
	}
	_, ok := sectionName(text)
	return !ok || !strings.HasPrefix(trimmed, "## tangdown:")
}
