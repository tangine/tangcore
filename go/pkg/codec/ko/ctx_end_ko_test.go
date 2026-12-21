//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestCtxEndKo — a 맥락[…] reference ends after its last index group; an unclosed index is -1
package ko

import (
	"testing"
)

func TestCtxEndKo(t *testing.T) {
	cases := map[string]int{
		"맥락[\"a\"][\"b\"] 에": len("맥락[\"a\"][\"b\"]"),
		"맥락[\"a\"]":          len("맥락[\"a\"]"),
		"맥락[\"a\"":           -1,
	}
	for in, want := range cases {
		if got := ctxEndKo(in); got != want {
			t.Errorf("ctxEndKo(%q) = %d, want %d", in, got, want)
		}
	}
}
