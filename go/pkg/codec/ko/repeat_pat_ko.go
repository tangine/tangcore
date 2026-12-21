//ff:func feature=tangdown type=parser control=selection
//ff:what repeatPatKo — wrap a compiled pattern node in ?, * or + (+ as the node followed by its *)
package ko

// repeatPatKo applies a pattern suffix to p: '?' (optional), '*' (zero or
// more), or '+' (one or more — p followed by p*).
func repeatPatKo(p *patKo, q byte) *patKo {
	switch q {
	case '?', '*':
		return &patKo{Op: q, Subs: []*patKo{p}}
	default:
		return &patKo{Op: 's', Subs: []*patKo{p, {Op: '*', Subs: []*patKo{p}}}}
	}
}
