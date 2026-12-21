//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what fenceRun — the fence character run (3+ '`' or '~') opening a line after at most three spaces, and the text after it
package scan

import "strings"

// fenceRun returns the run of fence characters ('`' or '~', three or more)
// that starts line after at most three leading spaces, and the text after the
// run; ok is false otherwise. It mirrors parser.fenceRun (CommonMark): four
// leading spaces make indented code, and a tab is not a fence indent.
func fenceRun(line string) (run, rest string, ok bool) {
	body := strings.TrimLeft(line, " ")
	if len(line)-len(body) > 3 || len(body) < 3 || (body[0] != '`' && body[0] != '~') {
		return "", "", false
	}
	n := 0
	for n < len(body) && body[n] == body[0] {
		n++
	}
	if n < 3 {
		return "", "", false
	}
	return body[:n], body[n:], true
}
