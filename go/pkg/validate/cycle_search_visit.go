//ff:func feature=tangdown type=validator control=iteration dimension=1 pattern=recursive
//ff:what cycleSearch.visit — DFS-visits one name, following its edges in declaration order
package validate

// visit marks name as on the active path, follows each outgoing edge in
// declaration order, then marks it finished.
func (s *cycleSearch) visit(name string) {
	s.state[name] = 1
	s.stack = append(s.stack, name)
	for _, next := range s.edges[name] {
		s.step(next)
	}
	s.stack = s.stack[:len(s.stack)-1]
	s.state[name] = 2
}
