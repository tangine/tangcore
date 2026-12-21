//ff:func feature=tangdown type=util control=sequence
//ff:what TestNodeNameOf — a declared Edge Id resolves, an undeclared one is an error
package stream

import "testing"

// TestNodeNameOf resolves a recorded node name and rejects an unknown Edge Id.
func TestNodeNameOf(t *testing.T) {
	d := newDec(testWire)
	d.nodeName[3] = "a"
	if got, err := nodeNameOf(d, 3); err != nil || got != "a" {
		t.Fatalf("nodeNameOf(3) = %q, %v; want a", got, err)
	}
	if _, err := nodeNameOf(d, 4); err == nil {
		t.Fatal("nodeNameOf(4): want error for an undeclared Edge Id")
	}
}
