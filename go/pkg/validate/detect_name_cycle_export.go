//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what DetectNameCycle — exported deterministic cycle search (sorted roots) returning every independent cycle once, for cross-package reuse
package validate

import "sort"

// DetectNameCycle runs the same 3-color DFS as detectNameCycles over edges
// (name -> reachable names), for reuse outside this package (the package
// check of tangeul/registry, whose cycles span documents, so the caller
// locates and words them itself). With no declaration order available it
// walks the edge sources in sorted order, so the result is deterministic.
// Every independent cycle is returned once, as the names from its re-entry
// name back to it ("a", "b", "a"); nil when edges is acyclic. It takes no
// Document, so exporting it does not weaken the "validate consumes only
// *ast.Document" contract.
func DetectNameCycle(edges map[string][]string) [][]string {
	order := make([]string, 0, len(edges))
	for n := range edges {
		order = append(order, n)
	}
	sort.Strings(order)
	s := &cycleSearch{edges: edges, state: make(map[string]int), seen: make(map[string]bool)}
	for _, name := range order {
		if s.state[name] == 0 {
			s.visit(name)
		}
	}
	return s.cycles
}
