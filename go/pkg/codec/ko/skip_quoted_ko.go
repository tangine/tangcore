//ff:func feature=tangdown type=parser control=sequence
//ff:what skipQuotedKo — index of the quote closing the one at s[i], or len(s) when unclosed
package ko

// skipQuotedKo returns the index of the quote that closes the "…" string or
// `…` name opening at s[i] (quoteEndKo), or len(s) when it is never closed, so
// a scanning loop resumes after it or stops.
func skipQuotedKo(s string, i int) int {
	n := quoteEndKo(s[i:])
	if n < 0 {
		return len(s)
	}
	return i + n - 1
}
