//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what chainSize — the name count n ≥ 3 whose chain expands to exactly m pair edges, or 0
package stream

// chainSize returns n when m == n(n-1)/2 for some n >= 3 — the number of names
// of a priority chain whose full pair expansion has m edges — and 0 otherwise.
func chainSize(m int) int {
	for n := 3; n*(n-1)/2 <= m; n++ {
		if n*(n-1)/2 == m {
			return n
		}
	}
	return 0
}
