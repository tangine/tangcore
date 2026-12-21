//ff:func feature=tangdown type=parser control=sequence
//ff:what opensClause — report whether the text left after a statement starts a clause or an element (a comma, a name, a block, or an EN keyword)
package parser

import "strings"

// opensClause reports whether rest, the text left after a complete statement,
// starts a clause or an element of that statement: a comma, a backtick name,
// a {…} or […] block, or an EN keyword (enKeywords). Such a rest is a broken
// or misplaced part of the statement (TGP-014) — a condition without its
// 'when', a block without its 'with' — not text left over (TGP-015).
func opensClause(rest string) bool {
	if strings.HasPrefix(rest, ",") || strings.HasPrefix(rest, "`") || strings.HasPrefix(rest, "{") || strings.HasPrefix(rest, "[") {
		return true
	}
	words := bareWords(rest)
	return len(words) > 0 && enKeywords[words[0]]
}
