//ff:func feature=tangdown type=parser control=sequence
//ff:what isFenceClose — report whether a line closes a fence opened with ch repeated n times
package parser

import "strings"

// isFenceClose reports whether line closes a fenced code block opened by n
// copies of ch: the same character, at least n of them, at most three leading
// spaces, and nothing but blanks after the run.
func isFenceClose(line string, ch byte, n int) bool {
	c, m, rest, ok := fenceRun(line)
	return ok && c == ch && m >= n && strings.TrimSpace(rest) == ""
}
