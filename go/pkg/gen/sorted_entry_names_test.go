//ff:func feature=tangdown type=util control=sequence
//ff:what TestSortedEntryNames — names come back sorted; no entries gives no names
package gen

import (
	"slices"
	"testing"
)

func TestSortedEntryNames(t *testing.T) {
	got := sortedEntryNames(map[string]funcsEntry{"b": {}, "c": {}, "a": {}})
	if !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Errorf("got %v, want [a b c]", got)
	}
	if got := sortedEntryNames(nil); len(got) != 0 {
		t.Errorf("nil: got %v", got)
	}
}
