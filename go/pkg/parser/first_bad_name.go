//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what firstBadName — find the first ill-formed backtick-quoted name in an item's text
package parser

import "strings"

// firstBadName scans text left to right for backtick-quoted names, skipping
// double-quoted string values (backslash escapes honored), and returns the
// first name nameProblem rejects with its reason. ok is false when every name
// is well-formed; an unclosed backtick ends the scan (the statement parser
// reports it).
func firstBadName(text string) (name, reason string, ok bool) {
	inQuote, escaped := false, false
	for i := 0; i < len(text); i++ {
		c := text[i]
		if inQuote || c == '"' {
			inQuote, escaped = quoteStep(c, inQuote, escaped)
			continue
		}
		if c != '`' {
			continue
		}
		end := strings.IndexByte(text[i+1:], '`')
		if end < 0 {
			return "", "", false
		}
		name = text[i+1 : i+1+end]
		if reason = nameProblem(name); reason != "" {
			return name, reason, true
		}
		i += end + 1
	}
	return "", "", false
}
