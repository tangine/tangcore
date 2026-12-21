//ff:func feature=tangdown type=parser control=iteration dimension=1 pattern=recursive
//ff:what parsePatAltKo — compile '|'-separated alternative sequences of a pattern
package ko

// parsePatAltKo compiles the '|'-separated alternative sequences starting at
// words[i] (parsePatSeqKo), returning an alternatives node and the index of
// the word that stopped it (a ')' or the end).
func parsePatAltKo(words []string, i int) (*patKo, int) {
	alt := &patKo{Op: 'a'}
	for {
		seq, j := parsePatSeqKo(words, i)
		alt.Subs = append(alt.Subs, seq)
		if j >= len(words) || words[j] != "|" {
			return alt, j
		}
		i = j + 1
	}
}
