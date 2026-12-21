//ff:func feature=tangdown type=parser control=sequence
//ff:what fenceStep — advance the fenced-code state by one line
package parser

// fenceStep classifies line given the open fence (ch repeated n times; n == 0
// when no fence is open). It reports whether line belongs to a fence and the
// fence state for the next line.
func fenceStep(line string, ch byte, n int) (bool, byte, int) {
	if n > 0 {
		if isFenceClose(line, ch, n) {
			return true, 0, 0
		}
		return true, ch, n
	}
	if c, m, ok := fenceOpen(line); ok {
		return true, c, m
	}
	return false, 0, 0
}
