//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what bareWords — an item's words outside names, strings and blocks, a trailing comma dropped
package parser

import "strings"

// bareWords splits text at its word cuts (wordCuts) and returns its words,
// each without a trailing comma; empty pieces are dropped. A backtick name,
// a string, or a block stays inside the word it belongs to.
func bareWords(text string) []string {
	var words []string
	from := 0
	for _, cut := range append(wordCuts(text), len(text)) {
		if w := strings.TrimSuffix(strings.TrimSpace(text[from:cut]), ","); w != "" {
			words = append(words, w)
		}
		from = cut
	}
	return words
}
