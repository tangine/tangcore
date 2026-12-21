//ff:func feature=tangdown type=parser control=sequence
//ff:what tangdownSectionName — extract the section name from a `## tangdown:X` heading
package parser

import "strings"

// tangdownSectionName extracts the section name from a `## tangdown:<Name>` heading
// line: a level-2 ATX heading whose text starts with exactly "tangdown:" after a
// single space. It reports ok=false for any other heading or non-heading line
// (near-misses are reported by isMalformedTangdownHeader).
func tangdownSectionName(line string) (string, bool) {
	if headingLevel(line) != 2 {
		return "", false
	}
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, "## tangdown:") {
		return "", false
	}
	name := strings.TrimSpace(strings.TrimPrefix(trimmed, "## tangdown:"))
	if name == "" {
		return "", false
	}
	return name, true
}
