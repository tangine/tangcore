//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestTakeQuotedKo — leading spaces, empty and Hangul keys, and the missing/unterminated-quote failures
package ko

import "testing"

// TestTakeQuotedKo checks that takeQuotedKo reads one double-quoted literal
// after leading spaces/tabs and returns the rest, and reports ok=false for text
// not starting with '"' and for an unterminated literal.
func TestTakeQuotedKo(t *testing.T) {
	ok := []struct{ in, key, rest string }{
		{"\"list\", x", "list", ", x"},
		{" \t\"금액\"으로", "금액", "으로"},
		{"\"\"", "", ""},
	}
	for _, c := range ok {
		key, rest, found := takeQuotedKo(c.in)
		if !found || key != c.key || rest != c.rest {
			t.Errorf("%q = %q, %q, %v", c.in, key, rest, found)
		}
	}
	for _, in := range []string{"list\"", "`list`", "\"list"} {
		if _, _, found := takeQuotedKo(in); found {
			t.Errorf("%q: expected ok=false", in)
		}
	}
}
