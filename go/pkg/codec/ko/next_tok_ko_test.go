//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestNextTokKo — the delimiter unit at the start of a string: name, block, list, string, comma, ctx reference, or bare run
package ko

import (
	"fmt"
	"testing"
)

func TestNextTokKo(t *testing.T) {
	cases := map[string]string{
		"`a`.`b` 는":   "[1:`a`.`b`] 7 true",
		"`a":          "[0:] 0 false",
		"{a: 1} 로":    "[2:{a: 1}] 6 true",
		"{a: 1":       "[2:] -1 false",
		"[1, 2] 중":    "[3:[1, 2]] 6 true",
		"\"s\" 와":     "[5:\"s\"] 3 true",
		"\"s":         "[5:] -1 false",
		", 타입":        "[8:,] 1 true",
		"맥락[\"k\"] 에": "[4:맥락[\"k\"]] 11 true",
		"맥락[\"k\"":    "[4:] -1 false",
		"650과 `x`":    "[6:650 0:과] 6 true",
		"끝":           "[0:끝] 3 true",
	}
	for in, want := range cases {
		toks, n, ok := nextTokKo(in)
		got := ""
		for _, tk := range toks {
			got += fmt.Sprintf(" %d:%s", tk.Kind, tk.Text)
		}
		if got = fmt.Sprintf("[%s] %d %v", got[1:], n, ok); got != want {
			t.Errorf("nextTokKo(%q) = %q, want %q", in, got, want)
		}
	}
}
