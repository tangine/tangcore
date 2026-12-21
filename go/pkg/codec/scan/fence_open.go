//ff:func feature=tangdown type=parser control=sequence
//ff:what fenceOpen — return the fence run (``` or ~~~, 3+) opening a code block, or ""
package scan

import "strings"

// fenceOpen returns the run of backticks or tildes (three or more, after at
// most three leading spaces — fenceRun) that opens a fenced code block on
// line, or "" when line does not open a fence. As in the EN parser
// (parser.fenceOpen, CommonMark), a backtick fence's info string may not
// contain a backtick, so a one-line "```x```" is inline code, not a fence. The
// returned run is the minimum closing fence.
func fenceOpen(line string) string {
	run, rest, ok := fenceRun(line)
	if !ok || (run[0] == '`' && strings.Contains(rest, "`")) {
		return ""
	}
	return run
}
