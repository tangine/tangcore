//ff:func feature=tangdown type=parser control=selection pattern=recursive
//ff:what matchPatKo — backtracking match of a pattern node at toks[i], continuing with k
package ko

// matchPatKo matches the pattern node p at toks[i] in continuation-passing
// style: for every way p can match (sequence, alternatives in order, optional
// and greedy repetition tried longest first), it calls k with the index after
// the match and the captures so far, and reports whether some k succeeded.
func matchPatKo(p *patKo, toks []tokKo, i int, caps []capKo, k func(int, []capKo) bool) bool {
	switch p.Op {
	case 's':
		return matchSeqKo(p.Subs, toks, i, caps, k)
	case 'a':
		return matchAltKo(p.Subs, toks, i, caps, k)
	case '?':
		return matchPatKo(p.Subs[0], toks, i, caps, k) || k(i, caps)
	case '*':
		more := func(j int, c []capKo) bool { return j > i && matchPatKo(p, toks, j, c, k) }
		return matchPatKo(p.Subs[0], toks, i, caps, more) || k(i, caps)
	}
	n, ok := matchElemKo(p, toks, i)
	if ok && p.Cap != "" {
		caps = append(caps[:len(caps):len(caps)], capKo{Name: p.Cap, Tok: toks[i]})
	}
	return ok && k(i+n, caps)
}
