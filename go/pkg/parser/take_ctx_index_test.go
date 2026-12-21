//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestTakeCtxIndex — one well-formed ["key"] index, and the missing-bracket/quote failures
package parser

import "testing"

// TestTakeCtxIndex checks that takeCtxIndex reads one ["key"] index at the start
// of s and reports ok=false for anything else.
func TestTakeCtxIndex(t *testing.T) {
	if key, rest, ok := takeCtxIndex("[\"a\"][\"b\"]"); !ok || key != "a" || rest != "[\"b\"]" {
		t.Errorf("got %q, %q, %v", key, rest, ok)
	}
	for _, in := range []string{"\"a\"]", "[a]", "[\"a\"", " [\"a\"]"} {
		if _, _, ok := takeCtxIndex(in); ok {
			t.Errorf("%q: expected ok=false", in)
		}
	}
}
