//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestWordCuts — word boundaries are blanks outside names, quotes and brackets
package parser

import (
	"slices"
	"testing"
)

func TestWordCuts(t *testing.T) {
	cases := map[string][]int{
		"a b":                 {1},
		"`a b` c":             {5},
		"\"a \\\" b\" c":      {8},
		"{a: [1, 2]} x":       {11},
		"a\tb  c":             {1, 3, 4},
		"`x` means \"a b\" z": {3, 9, 15},
	}
	for in, want := range cases {
		if got := wordCuts(in); !slices.Equal(got, want) {
			t.Errorf("wordCuts(%q) = %v, want %v", in, got, want)
		}
	}
}
