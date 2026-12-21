//ff:func feature=tangdown type=util control=sequence
//ff:what TestStackIndex — the position of a package on the active path, -1 when absent
package registry

import "testing"

func TestStackIndex(t *testing.T) {
	stack := []*tangdownPackage{{Abs: "/x/a"}, {Abs: "/x/b"}}
	if i := stackIndex(stack, "/x/b"); i != 1 {
		t.Fatalf("stackIndex(b) = %d, want 1", i)
	}
	if i := stackIndex(stack, "/x/c"); i != -1 {
		t.Fatalf("stackIndex(c) = %d, want -1", i)
	}
}
