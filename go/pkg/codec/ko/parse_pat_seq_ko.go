//ff:func feature=tangdown type=parser control=iteration dimension=1 pattern=recursive
//ff:what parsePatSeqKo — compile a sequence of pattern items up to ')' or '|'
package ko

// parsePatSeqKo compiles the pattern items from words[i] up to a ')' or '|'
// (or the end): an element (parsePatElemKo) or a parenthesized group of
// alternatives (parsePatAltKo) with an optional ?/*/+ suffix word. It returns
// the sequence node and the index of the word that stopped it. An unclosed
// group panics: patterns are fixed source constants.
func parsePatSeqKo(words []string, i int) (*patKo, int) {
	seq := &patKo{Op: 's'}
	for i < len(words) && words[i] != ")" && words[i] != "|" {
		if words[i] != "(" {
			seq.Subs = append(seq.Subs, parsePatElemKo(words[i]))
			i++
			continue
		}
		g, j := parsePatAltKo(words, i+1)
		if j >= len(words) || words[j] != ")" {
			panic("ko: unclosed group in pattern")
		}
		i = j + 1
		if i < len(words) && len(words[i]) == 1 && (words[i] == "?" || words[i] == "*" || words[i] == "+") {
			g = repeatPatKo(g, words[i][0])
			i++
		}
		seq.Subs = append(seq.Subs, g)
	}
	return seq, i
}
