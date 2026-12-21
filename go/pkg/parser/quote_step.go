//ff:func feature=tangdown type=parser control=selection
//ff:what quoteStep — advance the double-quoted-string state by one byte
package parser

// quoteStep returns the in-quote and escape state after byte c, given the
// state before it: a '"' outside a string opens one, an unescaped '"' inside
// closes it, and a '\' inside escapes the next byte.
func quoteStep(c byte, inQuote, escaped bool) (bool, bool) {
	switch {
	case !inQuote:
		return c == '"', false
	case escaped:
		return true, false
	case c == '\\':
		return true, true
	}
	return c != '"', false
}
