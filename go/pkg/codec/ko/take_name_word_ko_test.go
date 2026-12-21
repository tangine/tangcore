//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestTakeNameWordKo — ASCII/Hangul/underscore names, leading spaces, and digit-led or empty input
package ko

import "testing"

// TestTakeNameWordKo checks that takeNameWordKo reads a run of letters, digits,
// and '_' that does not start with a digit, and finds nothing otherwise.
func TestTakeNameWordKo(t *testing.T) {
	ok := []struct{ in, name, rest string }{
		{" list: x", "list", ": x"},
		{"합계를", "합계를", ""},
		{"_a1 을", "_a1", " 을"},
		{"token-hash 를", "token-hash", " 를"},
		{"a-b- 를", "a-b", "- 를"},
	}
	for _, c := range ok {
		name, rest, found := takeNameWordKo(c.in)
		if !found || name != c.name || rest != c.rest {
			t.Errorf("%q = %q, %q, %v", c.in, name, rest, found)
		}
	}
	for _, in := range []string{"1a", "", ": x", "\"a\"", "-a"} {
		if _, _, found := takeNameWordKo(in); found {
			t.Errorf("%q: expected not found", in)
		}
	}
}
