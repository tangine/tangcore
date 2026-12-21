//ff:func feature=tangdown type=util control=sequence
//ff:what TestDeferName — a known node name is set at once, an unknown one is queued
package stream

import "testing"

// TestDeferName sets a known name immediately and queues an unknown one.
func TestDeferName(t *testing.T) {
	d := newDec(testWire)
	d.nodeName[1] = "a"
	var got string
	deferName(d, 1, "x", func(n string) { got = n })
	if got != "a" || len(d.late) != 0 {
		t.Fatalf("known: got %q, late %d", got, len(d.late))
	}
	deferName(d, 2, "x", func(n string) { got = n })
	if got != "a" || len(d.late) != 1 || d.late[0].tid != 2 {
		t.Fatalf("unknown: got %q, late %+v", got, d.late)
	}
}
