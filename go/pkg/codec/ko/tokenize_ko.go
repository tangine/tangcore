//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what tokenizeKo — split a KO statement into delimiter-unit tokens
package ko

import "strings"

// tokenizeKo splits a statement's text into delimiter units (nextTokKo):
// backtick name chains, {…} blocks, […] lists, 맥락[…] ctx references, "…"
// strings, numbers, percents, commas, and bare words — a particle written
// flush against a closing delimiter or after a non-Hangul character becomes
// its own word. Blanks only separate tokens; each token records its byte
// span (spanToksKo). ok is false when an opening
// delimiter is never closed.
func tokenizeKo(s string) ([]tokKo, bool) {
	var toks []tokKo
	off := 0
	for {
		rest := strings.TrimLeft(s[off:], " \t")
		off = len(s) - len(rest)
		if rest == "" {
			return toks, true
		}
		t, n, ok := nextTokKo(rest)
		if !ok {
			return nil, false
		}
		toks = append(toks, spanToksKo(t, off, off+n)...)
		off += n
	}
}
