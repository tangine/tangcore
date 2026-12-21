//ff:func feature=tangdown type=util control=sequence
//ff:what TestTextsOf — TEXT ids resolve to their strings in order; an empty list is nil; an unknown id errors
package stream

import (
	"reflect"
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

func TestTextsOf(t *testing.T) {
	d := newDec(testWire)
	d.texts[3], d.texts[4] = "a", "b"
	if got, err := textsOf(d, []tangine.TID{4, 3}); err != nil || !reflect.DeepEqual(got, []string{"b", "a"}) {
		t.Fatalf("got %v, %v", got, err)
	}
	if got, err := textsOf(d, nil); err != nil || got != nil {
		t.Fatalf("empty: %v, %v", got, err)
	}
	if _, err := textsOf(d, []tangine.TID{3, 5}); err == nil {
		t.Fatal("unknown Text id: want error")
	}
}
