//ff:func feature=tangdown type=rule control=sequence
//ff:what readProblem — why a context key read at a body step may find nothing there (TGV-041), or "" when it is there
package registry

import "fmt"

// readProblem judges a read of key at step n of a body (if-else, one level):
// the key is there when the host provides it (host), when a `required` line
// at or before n declares it (requires) or when a do statement before n
// writes it (writes; a do at n itself runs after its arguments and its
// condition are read). Otherwise a later write means the read comes too
// early; with no write in the body the read is a problem only when the
// host's keys are known (host non-nil) — unknown host keys may hold it.
func readProblem(key string, n int, writes, requires map[string]int, host map[string]bool) string {
	if host[key] {
		return ""
	}
	if r, ok := requires[key]; ok && r <= n {
		return ""
	}
	w, written := writes[key]
	if written && w < n {
		return ""
	}
	if written {
		return fmt.Sprintf("before step %d writes it", w)
	}
	if host != nil {
		return "but no earlier step writes or requires it and the host does not provide it"
	}
	return ""
}
