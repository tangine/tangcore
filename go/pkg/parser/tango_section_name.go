//ff:func feature=tango type=parser control=sequence
//ff:what tangoSectionName — extract the section name from a `## tango:X` heading
package parser

import "strings"

// tangoSectionName extracts the section name from a `## tango:<Name>` heading
// line: a level-2 ATX heading whose text starts with exactly "tango:" after a
// single space. It reports ok=false for any other heading or non-heading line
// (near-misses are reported by isMalformedTangoHeader).
func tangoSectionName(line string) (string, bool) {
	if headingLevel(line) != 2 {
		return "", false
	}
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, "## tango:") {
		return "", false
	}
	name := strings.TrimSpace(strings.TrimPrefix(trimmed, "## tango:"))
	if name == "" {
		return "", false
	}
	return name, true
}
