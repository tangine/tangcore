//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestOpensClause — punctuation, names, blocks, lists and keywords open a clause; other words and empty text do not
package parser

import "testing"

// TestOpensClause covers every branch of opensClause.
func TestOpensClause(t *testing.T) {
	cases := map[string]bool{
		", x":    true,
		"`a`":    true,
		"{a: 1}": true,
		"[1]":    true,
		"with x": true,
		"extra":  false,
		"":       false,
	}
	for in, want := range cases {
		if got := opensClause(in); got != want {
			t.Errorf("opensClause(%q) = %v, want %v", in, got, want)
		}
	}
}
