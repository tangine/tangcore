//ff:func feature=tangdown type=util control=sequence
//ff:what TestNodeTexts — with/grounds lists resolve; an unknown id in either errors
package stream

import (
	"reflect"
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

// TestNodeTexts resolves both lists and fails on a bad With or Grounds id.
func TestNodeTexts(t *testing.T) {
	d := newDec(testWire)
	d.texts[1], d.texts[2] = "w", "g"
	w, g, err := nodeTexts(d, tangine.NodePacket{With: []tangine.TID{1}, Grounds: []tangine.TID{2}})
	if err != nil || !reflect.DeepEqual(w, []string{"w"}) || !reflect.DeepEqual(g, []string{"g"}) {
		t.Fatalf("got %v %v %v", w, g, err)
	}
	if _, _, err := nodeTexts(d, tangine.NodePacket{With: []tangine.TID{9}}); err == nil {
		t.Error("bad With: want error")
	}
	if _, _, err := nodeTexts(d, tangine.NodePacket{Grounds: []tangine.TID{9}}); err == nil {
		t.Error("bad Grounds: want error")
	}
}
