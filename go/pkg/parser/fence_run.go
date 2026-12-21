//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what fenceRun — split a line into its code-fence character run and the text after it
package parser

import "strings"

// fenceRun reports the fence character ('`' or '~') and run length of line
// when, after at most three leading spaces, it starts with three or more of
// the same fence character; rest is the text after the run. ok is false
// otherwise.
func fenceRun(line string) (ch byte, n int, rest string, ok bool) {
	body := strings.TrimLeft(line, " ")
	if len(line)-len(body) > 3 || len(body) < 3 || (body[0] != '`' && body[0] != '~') {
		return 0, 0, "", false
	}
	ch = body[0]
	for n < len(body) && body[n] == ch {
		n++
	}
	if n < 3 {
		return 0, 0, "", false
	}
	return ch, n, body[n:], true
}
