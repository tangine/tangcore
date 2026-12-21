//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestSpanToksKo — token spans read back the source verbatim, split runs included
package ko

import "testing"

func TestSpanToksKo(t *testing.T) {
	src := "  `a`  75% 0.5의 \"x\"로"
	toks, _ := tokenizeKo(src)
	want := []string{"`a`", "75%", "0.5", "의", "\"x\"", "로"}
	if len(toks) != len(want) {
		t.Fatalf("got %d tokens", len(toks))
	}
	for i, tk := range toks {
		if got := src[tk.Off:tk.End]; got != want[i] {
			t.Errorf("token %d spans %q, want %q", i, got, want[i])
		}
	}
}
