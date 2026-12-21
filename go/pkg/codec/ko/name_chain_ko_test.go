//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestNameChainKo — one backtick name or a dot-joined chain; an unclosed first name fails, an unclosed later one ends the chain
package ko

import (
	"fmt"
	"testing"
)

func TestNameChainKo(t *testing.T) {
	cases := map[string]string{
		"`a` 는":       "`a` [a] 3 true",
		"`a`.`b`.`c`": "`a`.`b`.`c` [a b c] 11 true",
		"`a`.`b":      "`a` [a] 3 true",
		"`a`. `b`":    "`a` [a] 3 true",
		"`a":          " [] 0 false",
	}
	for in, want := range cases {
		tk, n, ok := nameChainKo(in)
		if got := fmt.Sprintf("%s %v %d %v", tk.Text, tk.Parts, n, ok); got != want {
			t.Errorf("nameChainKo(%q) = %q, want %q", in, got, want)
		}
	}
}
