//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestFenceCloses — tests fenceCloses for matching, longer, shorter, and text-bearing closers
package scan

import "testing"

func TestFenceCloses(t *testing.T) {
	cases := []struct {
		t, fence string
		want     bool
	}{
		{"```", "```", true},
		{"`````", "```", true},
		{"``", "```", false},
		{"``` x", "```", false},
		{"~~~", "```", false},
	}
	for _, c := range cases {
		if got := fenceCloses(c.t, c.fence); got != c.want {
			t.Errorf("fenceCloses(%q, %q) = %v, want %v", c.t, c.fence, got, c.want)
		}
	}
}
