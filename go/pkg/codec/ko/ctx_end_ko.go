//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what ctxEndKo — offset just past a 맥락[…][…] ctx reference at the start of s
package ko

// ctxEndKo returns the offset just past a ctx reference at the start of s:
// 맥락 followed directly by one or more […] index groups (delimEndKo); s
// must start with 맥락[. It returns -1 when an index is never closed.
func ctxEndKo(s string) int {
	n := len("맥락")
	for n < len(s) && s[n] == '[' {
		m := delimEndKo(s[n:])
		if m < 0 {
			return -1
		}
		n += m
	}
	return n
}
