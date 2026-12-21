//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what doCondEndKo — byte offset where a do statement's condition text ends
package ko

import "strings"

// doCondEndKo returns the offset in rest (the text after the condition node) at
// which the condition — a bare 면 or a 확신 gate — ends: the first 한 번만/한번만,
// '{' argument block, or backtick function ref, whichever comes first. It
// returns -1 when none of them occurs.
func doCondEndKo(rest string) int {
	end := -1
	for _, m := range []string{"한 번만", "한번만", "{", "`"} {
		if i := strings.Index(rest, m); i >= 0 && (end < 0 || i < end) {
			end = i
		}
	}
	return end
}
