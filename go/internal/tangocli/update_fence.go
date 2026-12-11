//ff:func feature=cli type=command control=sequence
//ff:what updateFence — track ``` / ~~~ fenced code blocks line by line
package tangocli

import "strings"

// updateFence advances the fenced-code-block state for one line. open is the
// opening fence run of the block the scan is inside ("" outside any block). It
// returns the new state and whether line belongs to a fence (an opening or
// closing fence line, or a line inside the block) and must not be read as a
// header. A block closes on a line holding only a run of the same fence
// character at least as long as the opening run (CommonMark).
func updateFence(open, line string) (string, bool) {
	t := strings.TrimSpace(line)
	run := fenceRun(t)
	if open == "" {
		return run, run != ""
	}
	if run != "" && run[0] == open[0] && len(run) >= len(open) && len(run) == len(t) {
		return "", true
	}
	return open, true
}
