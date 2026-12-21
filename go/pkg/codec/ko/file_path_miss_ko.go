//ff:func feature=tangdown type=parser control=sequence
//ff:what filePathMissKo — report whether a file definition is whole but for its path (not one quoted string)
package ko

// filePathMissKo reports whether toks are a file definition `x` 는 `loader`
// 을 <경로> 파일에서 읽는다 whose term name, loader and keywords are all in place
// but whose path is not one quoted string (missing, unquoted, or several) —
// a malformed definition value (TGP-018), as the EN parser reads 'from …'.
func filePathMissKo(toks []tokKo) bool {
	n := len(toks)
	if n < 4 || toks[0].Kind != tkNameKo || lastWordKo(toks) != "읽는다" || toks[n-2].Kind != tkWordKo || toks[n-2].Text != "파일에서" {
		return false
	}
	i := 1
	if toks[i].Kind == tkWordKo && (toks[i].Text == "은" || toks[i].Text == "는") {
		i++
	}
	if toks[i].Kind != tkNameKo {
		return false
	}
	i++
	if toks[i].Kind == tkWordKo && (toks[i].Text == "을" || toks[i].Text == "를") {
		i++
	}
	mid := toks[i : n-2]
	return len(mid) != 1 || mid[0].Kind != tkStringKo
}
