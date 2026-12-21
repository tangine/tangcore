//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what matchPatternKo — match a whole token list against a pattern and return its captures
package ko

// matchPatternKo reports whether p matches all of toks and returns the
// captures of the first full match by name, in source order (a repeated
// element captures several tokens).
func matchPatternKo(p *patKo, toks []tokKo) (map[string][]tokKo, bool) {
	var got []capKo
	ok := matchPatKo(p, toks, 0, nil, func(j int, c []capKo) bool {
		got = c
		return j == len(toks)
	})
	caps := map[string][]tokKo{}
	for _, c := range got {
		caps[c.Name] = append(caps[c.Name], c.Tok)
	}
	return caps, ok
}
