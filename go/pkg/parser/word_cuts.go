//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what wordCuts — the byte offsets of the blanks that separate an item's words outside names, strings and blocks
package parser

// wordCuts returns, in order, the byte offset of every blank (space or tab)
// in text that lies outside a backtick name, a double-quoted string and a
// {…}/[…] block — the places where an EN statement can be cut into a
// statement and the text left after it (trailOrMiss).
func wordCuts(text string) []int {
	var cuts []int
	depth, inName, inQuote, escaped := 0, false, false, false
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case inQuote || (c == '"' && !inName):
			inQuote, escaped = quoteStep(c, inQuote, escaped)
		case c == '`':
			inName = !inName
		case inName:
		case c == '{' || c == '[':
			depth++
		case c == '}' || c == ']':
			depth--
		case (c == ' ' || c == '\t') && depth == 0:
			cuts = append(cuts, i)
		}
	}
	return cuts
}
