//ff:func feature=tangdown type=parser control=selection
//ff:what nextTokKo — read the delimiter unit(s) at the start of s (no leading blank)
package ko

import "strings"

// nextTokKo reads the delimiter unit at the start of s (which does not start
// with a blank): a backtick name chain, a {…} block, a […] list, a "…"
// string, a comma, a 맥락[…] ctx reference, or else a bare run up to the next
// blank, comma, or opening delimiter (classifyRunKo — it may yield two
// tokens). It returns the tokens, the bytes consumed, and false when an
// opening delimiter is never closed.
func nextTokKo(s string) ([]tokKo, int, bool) {
	switch s[0] {
	case '`':
		t, n, ok := nameChainKo(s)
		return []tokKo{t}, n, ok
	case '{', '[':
		n := delimEndKo(s)
		kind := tkBlockKo
		if s[0] == '[' {
			kind = tkListKo
		}
		return []tokKo{{Kind: kind, Text: s[:max(n, 0)]}}, n, n > 0
	case '"':
		n := quoteEndKo(s)
		return []tokKo{{Kind: tkStringKo, Text: s[:max(n, 0)]}}, n, n > 0
	case ',':
		return []tokKo{{Kind: tkCommaKo, Text: ","}}, 1, true
	}
	if strings.HasPrefix(s, "맥락[") {
		n := ctxEndKo(s)
		return []tokKo{{Kind: tkCtxKo, Text: s[:max(n, 0)]}}, n, n > 0
	}
	n := strings.IndexAny(s, " \t,`{[\"")
	if n < 0 {
		n = len(s)
	}
	return classifyRunKo(s[:n]), n, true
}
