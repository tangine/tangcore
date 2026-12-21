//ff:func feature=tangdown type=validator control=sequence
//ff:what TestJoinArgPath — a top-level name stays bare; a nested name joins with a dot
package validate

import "testing"

// TestJoinArgPath checks both branches of joinArgPath.
func TestJoinArgPath(t *testing.T) {
	if got := joinArgPath("", "claims"); got != "claims" {
		t.Errorf("top level = %q, want claims", got)
	}
	if got := joinArgPath("items[0]", "a"); got != "items[0].a" {
		t.Errorf("nested = %q, want items[0].a", got)
	}
}
