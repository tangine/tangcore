//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what isHeading — report whether a line's text is a markdown ATX heading (≤3 spaces, 1-6 `#` then space or end)
package scan

import "strings"

// isHeading reports whether text is a markdown ATX heading: at most three
// leading spaces, one to six `#`, then a space, a tab, or the end of the line
// (CommonMark, as parser.headingLevel). A heading closes a section's scope. A
// `#` line that is not a heading (`#tag`, `#2 note`, `#######`, a line indented
// four spaces or by a tab) does not close a section; inside one it is an
// unreadable line.
func isHeading(text string) bool {
	body := strings.TrimLeft(text, " ")
	if len(text)-len(body) > 3 {
		return false
	}
	n := 0
	for n < len(body) && body[n] == '#' {
		n++
	}
	if n == 0 || n > 6 {
		return false
	}
	return n == len(body) || body[n] == ' ' || body[n] == '\t'
}
