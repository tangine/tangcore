//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what matchWordsKo — report whether the bare words ws appear at toks[i:]
package ko

// matchWordsKo reports whether toks[i:] starts with the bare words ws, in
// order (a multi-word keyword such as 한 번만 spans several tokens).
func matchWordsKo(ws []string, toks []tokKo, i int) bool {
	if i+len(ws) > len(toks) {
		return false
	}
	for j, w := range ws {
		if toks[i+j].Kind != tkWordKo || toks[i+j].Text != w {
			return false
		}
	}
	return true
}
