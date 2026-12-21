//ff:func feature=tangdown type=validator control=sequence
//ff:what TestCycleSearchVisit — visit walks edges, finishes names and leaves the stack empty
package validate

import "testing"

func TestCycleSearchVisit(t *testing.T) {
	s := &cycleSearch{edges: map[string][]string{"a": {"b"}, "b": {"a"}}, state: map[string]int{}, seen: map[string]bool{}}
	s.visit("a")
	if s.state["a"] != 2 || s.state["b"] != 2 || len(s.stack) != 0 || len(s.cycles) != 1 {
		t.Fatalf("state=%v stack=%v cycles=%v", s.state, s.stack, s.cycles)
	}
	leaf := &cycleSearch{edges: map[string][]string{}, state: map[string]int{}, seen: map[string]bool{}}
	leaf.visit("x")
	if leaf.state["x"] != 2 || len(leaf.cycles) != 0 {
		t.Fatalf("leaf: %v %v", leaf.state, leaf.cycles)
	}
}
