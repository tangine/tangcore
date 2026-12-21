//ff:func feature=tangdown type=parser control=sequence
//ff:what TestItemLineNos — tests itemLineNos collects nested item line numbers
package scan

import (
	"reflect"
	"testing"
)

func TestItemLineNos(t *testing.T) {
	items := []Item{{No: 1, Children: []Item{{No: 2, Children: []Item{{No: 3}}}}}, {No: 5}}
	seen := map[int]bool{}
	itemLineNos(items, seen)
	want := map[int]bool{1: true, 2: true, 3: true, 5: true}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("itemLineNos = %v, want %v", seen, want)
	}
	itemLineNos(nil, seen)
	if len(seen) != 4 {
		t.Errorf("nil items changed the set: %v", seen)
	}
}
