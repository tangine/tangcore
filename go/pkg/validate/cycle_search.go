//ff:type feature=tangdown type=model
//ff:what cycleSearch — DFS state for detectNameCycles (colors, active stack, found cycles)
package validate

// cycleSearch holds the DFS state of one detectNameCycles run: the edge
// graph, each name's color (0 unvisited, 1 on the active path, 2 finished),
// the active path, every cycle found (in discovery order) and the keys of
// cycles already recorded (so a duplicated edge never reports twice).
type cycleSearch struct {
	edges  map[string][]string
	state  map[string]int
	stack  []string
	cycles [][]string
	seen   map[string]bool
}
