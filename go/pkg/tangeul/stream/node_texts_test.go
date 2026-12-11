//ff:func feature=tango type=util control=sequence
//ff:what TestNodeTexts — with/grounds lists resolve; an unknown id in either errors
package stream

import (
	"reflect"
	"testing"

	"github.com/geul-org/gogeul/pkg/toulmin"
)

// TestNodeTexts resolves both lists and fails on a bad With or Grounds id.
func TestNodeTexts(t *testing.T) {
	d := newDec(testWire)
	d.texts[1], d.texts[2] = "w", "g"
	w, g, err := nodeTexts(d, toulmin.NodePacket{With: []toulmin.TID{1}, Grounds: []toulmin.TID{2}})
	if err != nil || !reflect.DeepEqual(w, []string{"w"}) || !reflect.DeepEqual(g, []string{"g"}) {
		t.Fatalf("got %v %v %v", w, g, err)
	}
	if _, _, err := nodeTexts(d, toulmin.NodePacket{With: []toulmin.TID{9}}); err == nil {
		t.Error("bad With: want error")
	}
	if _, _, err := nodeTexts(d, toulmin.NodePacket{Grounds: []toulmin.TID{9}}); err == nil {
		t.Error("bad Grounds: want error")
	}
}
