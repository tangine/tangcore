//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestDelimEndKo — a {…} or […] ends at its matching closer, past nested pairs, strings and names; unclosed is -1
package ko

import (
	"testing"
)

func TestDelimEndKo(t *testing.T) {
	cases := map[string]int{
		"{a: \"}\\\"\"} 로": len("{a: \"}\\\"\"}"),
		"[1, [2], `]`] x":  len("[1, [2], `]`]"),
		"{a: {b: 1}}":      len("{a: {b: 1}}"),
		"{a: 1":            -1,
		"[1, \"]":          -1,
	}
	for in, want := range cases {
		if got := delimEndKo(in); got != want {
			t.Errorf("delimEndKo(%q) = %d, want %d", in, got, want)
		}
	}
}
