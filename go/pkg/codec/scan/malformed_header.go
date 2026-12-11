//ff:func feature=tango type=parser control=sequence
//ff:what malformedHeader — report whether a line looks like a tango section header but is not `## tango:<Name>`
package scan

import "strings"

// malformedHeader reports whether text is meant as a tango section header but
// is not the exact `## tango:<Name>` form: `##tango:`, `### tango:`, `# tango:`,
// `## Tango:`, `##  tango:`, or `## tango:` with an empty name. The test strips
// the leading `#` run and blanks and checks for a case-insensitive `tango:`.
func malformedHeader(text string) bool {
	trimmed := strings.TrimSpace(text)
	if !strings.HasPrefix(trimmed, "#") {
		return false
	}
	rest := strings.TrimLeft(strings.TrimLeft(trimmed, "#"), " \t")
	if !strings.HasPrefix(strings.ToLower(rest), "tango") {
		return false
	}
	after := strings.TrimLeft(rest[len("tango"):], " \t")
	if !strings.HasPrefix(after, ":") {
		return false
	}
	_, ok := sectionName(text)
	return !ok || !strings.HasPrefix(trimmed, "## tango:")
}
