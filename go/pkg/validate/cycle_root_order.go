//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what cycleRootOrder — DFS root order: declaration order first, then remaining edge sources sorted
package validate

import "sort"

// cycleRootOrder returns the DFS root order for detectNameCycles: every name
// in order (declaration order) first, then any edge source not declared there
// (e.g. an undeclared attacker), sorted, so map iteration never decides it.
func cycleRootOrder(order []string, edges map[string][]string) []string {
	listed := make(map[string]bool, len(order))
	for _, n := range order {
		listed[n] = true
	}
	var rest []string
	for n := range edges {
		if !listed[n] {
			rest = append(rest, n)
		}
	}
	sort.Strings(rest)
	return append(append([]string{}, order...), rest...)
}
