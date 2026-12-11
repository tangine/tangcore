//ff:func feature=tango type=parser control=sequence
//ff:what isMalformedTangoHeader — detect a '#' line that looks like a tango section header but is not `## tango:<Name>`
package parser

import "strings"

// isMalformedTangoHeader reports whether line starts with '#' and, after the
// '#' run and blanks, reads "tango:" in any letter case — e.g. "##tango:X",
// "### tango:X", "# tango:X", "## Tango:X", "##  tango:X" or "## tango:" with
// no name — while tangoSectionName rejects it. Such a line was meant as a
// section header; silently treating it as prose would drop the section.
func isMalformedTangoHeader(line string) bool {
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, "#") {
		return false
	}
	if _, ok := tangoSectionName(line); ok {
		return false
	}
	rest := strings.ToLower(strings.TrimLeft(strings.TrimLeft(trimmed, "#"), " \t"))
	if !strings.HasPrefix(rest, "tango") {
		return false
	}
	return strings.HasPrefix(strings.TrimLeft(rest[len("tango"):], " \t"), ":")
}
