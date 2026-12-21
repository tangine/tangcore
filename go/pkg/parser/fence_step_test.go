//ff:func feature=tangdown type=parser control=sequence
//ff:what TestFenceStep — opening, staying inside, closing, and plain lines outside a fence
package parser

import "testing"

func TestFenceStep(t *testing.T) {
	in, ch, n := fenceStep("~~~~", 0, 0)
	if !in || ch != '~' || n != 4 {
		t.Fatalf("expected an opened fence, got %v %c %d", in, ch, n)
	}
	if in, ch, n = fenceStep("~~~", '~', 4); !in || ch != '~' || n != 4 {
		t.Fatalf("expected the fence to stay open, got %v %c %d", in, ch, n)
	}
	if in, _, n = fenceStep("~~~~", '~', 4); !in || n != 0 {
		t.Fatalf("expected the fence to close, got %v %d", in, n)
	}
	if in, _, n = fenceStep("text", 0, 0); in || n != 0 {
		t.Fatalf("expected a plain line, got %v %d", in, n)
	}
}
