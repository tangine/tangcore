//ff:func feature=tangdown type=validator control=sequence
//ff:what TestDetectNameCycle_Export — the exported cycle search returns each cycle once from its re-entry name, nil when acyclic
package validate

import (
	"reflect"
	"testing"
)

func TestDetectNameCycle_Export(t *testing.T) {
	edges := map[string][]string{"b": {"a"}, "a": {"b", "b"}, "c": {"c"}}
	want := [][]string{{"a", "b", "a"}, {"c", "c"}}
	if got := DetectNameCycle(edges); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got := DetectNameCycle(map[string][]string{"a": {"b"}, "b": {"c"}}); got != nil {
		t.Fatalf("acyclic: %v", got)
	}
}
