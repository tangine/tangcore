//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what matchElemKo — match one pattern element at toks[i], returning the tokens it spans
package ko

// matchElemKo matches the element p ('k' or 'w') at toks[i] and returns the
// number of tokens it spans: one for a token kind (any kind when Kind < 0; a
// name chain also within
// MaxParts names), the word count of the first matching keyword alternative.
func matchElemKo(p *patKo, toks []tokKo, i int) (int, bool) {
	if p.Op == 'k' {
		ok := i < len(toks) && (p.Kind < 0 || toks[i].Kind == p.Kind) && (p.MaxParts == 0 || len(toks[i].Parts) <= p.MaxParts)
		return 1, ok
	}
	for _, ws := range p.Words {
		if matchWordsKo(ws, toks, i) {
			return len(ws), true
		}
	}
	return 0, false
}
