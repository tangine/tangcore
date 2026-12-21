//ff:func feature=tangdown type=parser control=sequence
//ff:what sectionName — extract the verbatim name from a `## tangdown:<Name>` heading
package scan

import "strings"

// sectionName extracts the raw name from a `## tangdown:<Name>` heading line,
// matching the parser's tangdownSectionName rule. It reports ok=false for any
// other heading or non-heading line (a line indented four spaces is not a
// heading — isHeading). The name is kept verbatim; locale
// canonicalization is the codec's job.
func sectionName(text string) (string, bool) {
	if !isHeading(text) {
		return "", false
	}
	trimmed := strings.TrimSpace(text)
	if !strings.HasPrefix(trimmed, "## tangdown:") {
		return "", false
	}
	name := strings.TrimSpace(strings.TrimPrefix(trimmed, "## tangdown:"))
	if name == "" {
		return "", false
	}
	return name, true
}
