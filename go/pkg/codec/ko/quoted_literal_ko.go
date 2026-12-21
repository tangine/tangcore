//ff:func feature=tangdown type=parser control=sequence
//ff:what quotedLiteralKo — split a `"…"` literal into its value and the text after the closing quote
package ko

import "strings"

// quotedLiteralKo splits raw when it opens with a double quote and has a later
// closing quote (the last `"` in raw): value is the text between them (quotes are
// syntax) and suffix is whatever follows the closing quote, e.g. an attached
// particle (`"VIP"와`). ok is false when raw is not a quoted literal.
func quotedLiteralKo(raw string) (value, suffix string, ok bool) {
	if !strings.HasPrefix(raw, `"`) {
		return "", "", false
	}
	end := strings.LastIndex(raw, `"`)
	if end == 0 {
		return "", "", false
	}
	return raw[1:end], raw[end+1:], true
}
