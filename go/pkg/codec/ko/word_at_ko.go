//ff:func feature=tangdown type=parser control=sequence
//ff:what wordAtKo — the text of toks[i] when it is a bare word in range, else ""
package ko

// wordAtKo returns the text of toks[i] when i is in range and the token is a
// bare word (a keyword or a particle), else "".
func wordAtKo(toks []tokKo, i int) string {
	if i < 0 || i >= len(toks) || toks[i].Kind != tkWordKo {
		return ""
	}
	return toks[i].Text
}
