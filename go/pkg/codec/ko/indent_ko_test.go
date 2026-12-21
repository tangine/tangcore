//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestIndentKo — leading whitespace width, space 1 and tab 4
package ko

import (
	"testing"
)

func TestIndentKo(t *testing.T) {
	cases := map[string]int{"": 0, "x": 0, "  - a": 2, "\t- a": 4, " \t x": 6, "   ": 3}
	for in, want := range cases {
		if got := indentKo(in); got != want {
			t.Errorf("indentKo(%q) = %d, want %d", in, got, want)
		}
	}
}
