//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what cycleSearch.record — records the cycle closed by a back edge to name, once
package validate

import "strings"

// record extracts the cycle closed by a back edge to name — the active path
// from name to its top, plus name again — and appends it unless the very same
// cycle was already recorded (a repeated edge).
func (s *cycleSearch) record(name string) {
	start := 0
	for i, n := range s.stack {
		if n == name {
			start = i
		}
	}
	cyc := append(append([]string{}, s.stack[start:]...), name)
	key := strings.Join(cyc, "\x00")
	if s.seen[key] {
		return
	}
	s.seen[key] = true
	s.cycles = append(s.cycles, cyc)
}
