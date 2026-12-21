//ff:func feature=tangdown type=parser control=sequence
//ff:what lastWordKo — the sentence-final bare word of a token list ("" when it ends otherwise)
package ko

// lastWordKo returns the text of the last token when it is a bare word — the
// sentence-final keyword that selects a KO statement form — or "".
func lastWordKo(toks []tokKo) string {
	if len(toks) == 0 || toks[len(toks)-1].Kind != tkWordKo {
		return ""
	}
	return toks[len(toks)-1].Text
}
