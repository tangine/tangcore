//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestDoSpecPath — one- and two-step ctx paths render as []string literals
package gen

import "testing"

// TestDoSpecPath checks both path depths.
func TestDoSpecPath(t *testing.T) {
	if got := doSpecPath("total", ""); got != `[]string{"total"}` {
		t.Errorf("one step = %s", got)
	}
	if got := doSpecPath("user", "id"); got != `[]string{"user", "id"}` {
		t.Errorf("two steps = %s", got)
	}
}
