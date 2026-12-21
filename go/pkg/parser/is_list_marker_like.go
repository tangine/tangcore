//ff:func feature=tangdown type=parser control=selection
//ff:what isListMarkerLike — detect a line that looks like a list item but lacks a `- ` / `N. ` marker
package parser

// isListMarkerLike reports whether trimmed (a line that parseItemLine already
// rejected) still looks like a list item: a "*" or "+" bullet, a "-" not
// followed by a space ("-x", "-<TAB>", "---"), or a number followed by ")" or
// by "." without a space. TANGEUL accepts only "- " and "N. " markers, so such
// lines are errors rather than silently ignored prose.
func isListMarkerLike(trimmed string) bool {
	switch {
	case trimmed == "":
		return false
	case trimmed[0] == '-':
		return true
	case trimmed[0] == '*' || trimmed[0] == '+':
		return len(trimmed) == 1 || trimmed[1] == ' ' || trimmed[1] == '\t'
	}
	return isNumberMarkerLike(trimmed)
}
