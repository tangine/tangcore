//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what hasWordKo — report whether a token list holds the bare word w
package ko

// hasWordKo reports whether toks holds the bare word w (outside every
// delimiter — a word inside a name or a string is never a keyword).
func hasWordKo(toks []tokKo, w string) bool {
	for _, t := range toks {
		if t.Kind == tkWordKo && t.Text == w {
			return true
		}
	}
	return false
}
