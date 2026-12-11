//ff:func feature=cli type=command control=iteration dimension=1
//ff:what TestUpdateFence — updateFence opens, keeps, and closes ``` / ~~~ blocks per CommonMark run rules
package tangocli

import "testing"

func TestUpdateFence(t *testing.T) {
	cases := []struct {
		open, line, wantOpen string
		wantSkip             bool
	}{
		{"", "plain", "", false},
		{"", "  ```go", "```", true},
		{"```", "## tango:Subject", "```", true},
		{"```", "~~~", "```", true},
		{"````", "```", "````", true},
		{"```", "``` x", "```", true},
		{"```", " ````  ", "", true},
	}
	for _, c := range cases {
		gotOpen, gotSkip := updateFence(c.open, c.line)
		if gotOpen != c.wantOpen || gotSkip != c.wantSkip {
			t.Errorf("updateFence(%q, %q) = %q, %v; want %q, %v", c.open, c.line, gotOpen, gotSkip, c.wantOpen, c.wantSkip)
		}
	}
}
