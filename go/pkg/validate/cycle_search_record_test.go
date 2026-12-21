//ff:func feature=tangdown type=validator control=sequence
//ff:what TestCycleSearchRecord — record cuts the active path at the re-entry name and never records a cycle twice
package validate

import (
	"reflect"
	"testing"
)

func TestCycleSearchRecord(t *testing.T) {
	s := &cycleSearch{stack: []string{"x", "a", "b"}, seen: map[string]bool{}}
	s.record("a")
	s.record("a")
	if want := [][]string{{"a", "b", "a"}}; !reflect.DeepEqual(s.cycles, want) {
		t.Fatalf("got %v, want %v", s.cycles, want)
	}
}
