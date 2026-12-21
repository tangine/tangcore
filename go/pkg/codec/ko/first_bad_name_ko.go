//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what firstBadNameKo — find the first invalid backtick name in a statement, skipping quoted strings
package ko

import "strings"

// firstBadNameKo scans text left to right for backtick-quoted names, skipping
// double-quoted string values, and returns the first name nameProblemKo
// rejects with its reason. ok is false when every name is well formed; an
// unclosed backtick ends the scan (the statement parser reports it). It mirrors
// the EN parser's firstBadName.
func firstBadNameKo(text string) (name, reason string, ok bool) {
	inQuote := false
	for i := 0; i < len(text); i++ {
		c := text[i]
		if c == '"' || inQuote {
			inQuote = inQuote != (c == '"')
			continue
		}
		end := strings.IndexByte(text[i+1:], '`')
		if c != '`' || end < 0 {
			continue
		}
		name = text[i+1 : i+1+end]
		if reason = nameProblemKo(name); reason != "" {
			return name, reason, true
		}
		i += end + 1
	}
	return "", "", false
}
