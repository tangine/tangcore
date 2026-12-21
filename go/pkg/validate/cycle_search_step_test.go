//ff:func feature=tangdown type=validator control=sequence
//ff:what TestCycleSearchStep — step descends into unvisited, records on-path, skips finished names
package validate

import "testing"

func TestCycleSearchStep(t *testing.T) {
	s := &cycleSearch{edges: map[string][]string{}, state: map[string]int{"on": 1, "done": 2}, stack: []string{"on"}, seen: map[string]bool{}}
	s.step("done")
	if len(s.cycles) != 0 {
		t.Fatalf("finished name recorded: %v", s.cycles)
	}
	s.step("new")
	if s.state["new"] != 2 {
		t.Fatalf("unvisited name not descended: %v", s.state)
	}
	s.step("on")
	if len(s.cycles) != 1 || len(s.cycles[0]) != 2 {
		t.Fatalf("on-path name not recorded: %v", s.cycles)
	}
}
