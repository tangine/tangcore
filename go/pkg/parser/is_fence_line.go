//ff:func feature=tangdown type=parser control=sequence
//ff:what isFenceLine — report whether a line opens (or could close) a fenced code block
package parser

// isFenceLine reports whether line is a fence delimiter: a fence opening, or
// a bare run of three or more '`'/'~' that would close one.
func isFenceLine(line string) bool {
	if _, _, ok := fenceOpen(line); ok {
		return true
	}
	ch, n, _, ok := fenceRun(line)
	return ok && isFenceClose(line, ch, n)
}
