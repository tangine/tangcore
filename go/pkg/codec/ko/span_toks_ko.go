//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what spanToksKo — assign byte spans to the tokens read from one unit [off, end)
package ko

// spanToksKo sets Off/End on the tokens nextTokKo read from the source bytes
// [off, end): a lone token spans them all; when a run was split (a peeled
// particle), each later token takes its own text's length from the end and
// the first token keeps the rest.
func spanToksKo(toks []tokKo, off, end int) []tokKo {
	for i := len(toks) - 1; i >= 0; i-- {
		toks[i].End = end
		toks[i].Off = end - len(toks[i].Text)
		if i == 0 {
			toks[i].Off = off
		}
		end = toks[i].Off
	}
	return toks
}
