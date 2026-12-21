//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what unclosedOpenerKo — the delimiter that tokenizeKo finds never closed in a statement, and its offset
package ko

import "strings"

// unclosedOpenerKo walks s as tokenizeKo does and returns the opening
// delimiter of the unit that is never closed — '`', '{', '[', '"', or 'c' for
// a 맥락[…] reference — with its byte offset, or 0 and -1 when every unit
// closes.
func unclosedOpenerKo(s string) (byte, int) {
	off := 0
	for {
		rest := strings.TrimLeft(s[off:], " \t")
		off = len(s) - len(rest)
		if rest == "" {
			return 0, -1
		}
		_, n, ok := nextTokKo(rest)
		if !ok && strings.HasPrefix(rest, "맥락[") {
			return 'c', off
		}
		if !ok {
			return rest[0], off
		}
		off += n
	}
}
