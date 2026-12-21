//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestBoundaryAtKo — each block/particle boundary message and the well-formed case
package ko

import "testing"

// TestBoundaryAtKo covers every case of boundaryAtKo.
func TestBoundaryAtKo(t *testing.T) {
	w := func(s string) tokKo { return tokKo{Kind: tkWordKo, Text: s} }
	blk := tokKo{Kind: tkBlockKo, Text: "{}"}
	cases := []struct {
		toks []tokKo
		i    int
		want string
	}{
		{[]tokKo{w("해서"), blk, w("x")}, 1, "an output block {…} needs 에 쓴다 after it"},
		{[]tokKo{blk, w("x")}, 0, "an argument block {…} needs 로/으로 after it (an output block needs 해서 before it)"},
		{[]tokKo{w("해서"), w("x")}, 0, "expected an output block {…} after 해서"},
		{[]tokKo{w("x"), w("으로")}, 1, "expected an argument block {…} before 으로"},
		{[]tokKo{blk, w("로")}, 0, ""},
		{[]tokKo{w("해서"), blk, w("에")}, 1, ""},
	}
	for _, c := range cases {
		if got := boundaryAtKo(c.toks, c.i); got != c.want {
			t.Errorf("boundaryAtKo(%v, %d) = %q, want %q", c.toks, c.i, got, c.want)
		}
	}
}
