//ff:func feature=tangdown type=parser control=sequence pattern=recursive
//ff:what matchSeqKo — match a sequence of pattern nodes one after another
package ko

// matchSeqKo matches subs in order starting at toks[i], each continuing into
// the next, and finally calls k.
func matchSeqKo(subs []*patKo, toks []tokKo, i int, caps []capKo, k func(int, []capKo) bool) bool {
	if len(subs) == 0 {
		return k(i, caps)
	}
	return matchPatKo(subs[0], toks, i, caps, func(j int, c []capKo) bool { return matchSeqKo(subs[1:], toks, j, c, k) })
}
