//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestChainSize — edge counts that are and are not a full chain expansion
package stream

import "testing"

// TestChainSize maps triangular edge counts (n >= 3) to n and everything else to 0.
func TestChainSize(t *testing.T) {
	rows := map[int]int{0: 0, 1: 0, 2: 0, 3: 3, 4: 0, 5: 0, 6: 4, 10: 5, 11: 0}
	for m, want := range rows {
		if got := chainSize(m); got != want {
			t.Errorf("chainSize(%d) = %d, want %d", m, got, want)
		}
	}
}
