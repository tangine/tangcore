//ff:func feature=tangdown type=validator control=sequence
//ff:what TestCycleRootOrder — declared names first in order, then undeclared edge sources sorted
package validate

import (
	"reflect"
	"testing"
)

func TestCycleRootOrder(t *testing.T) {
	edges := map[string][]string{"b": {"a"}, "z": nil, "y": nil}
	got := cycleRootOrder([]string{"b", "a"}, edges)
	if want := []string{"b", "a", "y", "z"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got := cycleRootOrder(nil, nil); len(got) != 0 {
		t.Fatalf("empty: %v", got)
	}
}
