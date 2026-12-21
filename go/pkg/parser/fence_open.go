//ff:func feature=tangdown type=parser control=sequence
//ff:what fenceOpen — recognize a CommonMark fenced-code-block opening line
package parser

import "strings"

// fenceOpen reports the fence character and run length when line opens a
// fenced code block (``` or ~~~, at most three leading spaces). A backtick
// fence's info string may not contain a backtick (CommonMark), so a line like
// "```x```" is inline code, not a fence.
func fenceOpen(line string) (byte, int, bool) {
	ch, n, rest, ok := fenceRun(line)
	if !ok || (ch == '`' && strings.Contains(rest, "`")) {
		return 0, 0, false
	}
	return ch, n, true
}
