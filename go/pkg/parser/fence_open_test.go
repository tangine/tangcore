//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestFenceOpen — backtick and tilde fences open; inline code, short runs and deep indents do not
package parser

import "testing"

func TestFenceOpen(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want bool
	}{
		{"```", true}, {"```go", true}, {"~~~ x`y", true}, {"```x```", false}, {"``", false},
		{"    ```", false}, {"text", false},
	} {
		if got := func() bool { _, _, ok := fenceOpen(tc.in); return ok }(); got != tc.want {
			t.Errorf("fenceOpen(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
