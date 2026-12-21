//ff:func feature=tangdown type=util control=sequence
//ff:what TestAllowedNames — empty list reads "none", names are joined with ", "
package gen

import "testing"

func TestAllowedNames(t *testing.T) {
	if got := allowedNames(nil); got != "none" {
		t.Errorf("nil: got %q, want none", got)
	}
	if got := allowedNames([]string{"a", "b"}); got != "a, b" {
		t.Errorf("a, b: got %q", got)
	}
}
