//ff:func feature=tangdown type=util control=sequence
//ff:what statementSpan — 1-based byte columns where a line's statement starts (after indent and list marker) and ends
package diag

import "strings"

// statementSpan returns the 1-based byte column of the first byte of line's
// statement — after the indentation and a `- ` or `N. ` list marker — and the
// exclusive end column just past its last non-blank byte. A blank line gives
// (0, 0).
func statementSpan(line string) (start, end int) {
	trimmed := strings.TrimRight(line, " \t")
	body := strings.TrimLeft(trimmed, " \t")
	if body == "" {
		return 0, 0
	}
	off := len(trimmed) - len(body)
	off += markerLen(body)
	return off + 1, len(trimmed) + 1
}
