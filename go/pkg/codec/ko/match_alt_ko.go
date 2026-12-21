//ff:func feature=tangdown type=parser control=iteration dimension=1 pattern=recursive
//ff:what matchAltKo — try pattern alternatives in order
package ko

// matchAltKo tries each alternative at toks[i] in order and reports whether
// one of them (with its continuation k) succeeded.
func matchAltKo(alts []*patKo, toks []tokKo, i int, caps []capKo, k func(int, []capKo) bool) bool {
	for _, a := range alts {
		if matchPatKo(a, toks, i, caps, k) {
			return true
		}
	}
	return false
}
