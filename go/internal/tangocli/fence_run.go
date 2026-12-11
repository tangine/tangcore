//ff:func feature=cli type=command control=iteration dimension=1
//ff:what fenceRun — the leading ``` / ~~~ fence run of a trimmed line, or "" when it does not open a fence
package tangocli

// fenceRun returns the maximal leading run of '`' or '~' characters of the
// already-trimmed line t when that run is at least three long (a code fence
// marker), and "" otherwise.
func fenceRun(t string) string {
	if t == "" || (t[0] != '`' && t[0] != '~') {
		return ""
	}
	n := 0
	for n < len(t) && t[n] == t[0] {
		n++
	}
	if n < 3 {
		return ""
	}
	return t[:n]
}
