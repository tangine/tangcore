//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestTakeNameWord — ASCII/Hangul/underscore names, leading spaces, and digit-led or empty input
package parser

import "testing"

// TestTakeNameWord checks that takeNameWord reads a run of letters, digits, and
// '_' that does not start with a digit, and finds nothing otherwise.
func TestTakeNameWord(t *testing.T) {
	ok := []struct{ in, name, rest string }{
		{" list: x", "list", ": x"},
		{"합계:", "합계", ":"},
		{"_a1 ", "_a1", " "},
		{"token-hash: x", "token-hash", ": x"},
		{"a--b-: x", "a--b", "-: x"},
	}
	for _, c := range ok {
		name, rest, found := takeNameWord(c.in)
		if !found || name != c.name || rest != c.rest {
			t.Errorf("%q = %q, %q, %v", c.in, name, rest, found)
		}
	}
	for _, in := range []string{"1a", "", ": x", "-a"} {
		if _, _, found := takeNameWord(in); found {
			t.Errorf("%q: expected not found", in)
		}
	}
}
