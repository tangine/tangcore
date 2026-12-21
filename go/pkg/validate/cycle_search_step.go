//ff:func feature=tangdown type=validator control=selection pattern=recursive
//ff:what cycleSearch.step — follows one edge: descend, record a back-edge cycle, or skip a finished name
package validate

// step follows one edge to next: an unvisited name is descended into, a name
// on the active path closes a cycle (recorded), a finished name is skipped.
func (s *cycleSearch) step(next string) {
	switch s.state[next] {
	case 0:
		s.visit(next)
	case 1:
		s.record(next)
	}
}
