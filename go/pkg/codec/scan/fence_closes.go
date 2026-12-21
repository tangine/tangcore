//ff:func feature=tangdown type=parser control=sequence
//ff:what fenceCloses — report whether a line closes the open fence run
package scan

import "strings"

// fenceCloses reports whether line closes a code block opened by fence: after
// at most three leading spaces, a run of the same fence character at least as
// long as fence (fenceRun), and nothing but blanks after it. It mirrors
// parser.isFenceClose.
func fenceCloses(line, fence string) bool {
	run, rest, ok := fenceRun(line)
	return ok && run[0] == fence[0] && len(run) >= len(fence) && strings.TrimSpace(rest) == ""
}
