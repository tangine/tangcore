//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestTakeQuotedKey — leading spaces, empty literal, and the missing/unterminated-quote failures
package parser

import "testing"

// TestTakeQuotedKey checks that takeQuotedKey reads one double-quoted literal
// after leading spaces and returns the rest, and reports ok=false for text not
// starting with '"' and for an unterminated literal.
func TestTakeQuotedKey(t *testing.T) {
	ok := []struct{ in, key, rest string }{
		{"\"list\"], x", "list", "], x"},
		{"  \"a b\" }", "a b", " }"},
		{"\"\"", "", ""},
	}
	for _, c := range ok {
		key, rest, found := takeQuotedKey(c.in)
		if !found || key != c.key || rest != c.rest {
			t.Errorf("%q = %q, %q, %v", c.in, key, rest, found)
		}
	}
	for _, in := range []string{"list\"", "`list`", "\"list"} {
		if _, _, found := takeQuotedKey(in); found {
			t.Errorf("%q: expected ok=false", in)
		}
	}
}
