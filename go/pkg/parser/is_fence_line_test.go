//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestIsFenceLine — fence openers and bare closers are fence lines; other text is not
package parser

import "testing"

func TestIsFenceLine(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want bool
	}{
		{"```go", true}, {"~~~", true}, {"```x```", false}, {"text", false}, {"~~~ x", true},
	} {
		if got := isFenceLine(tc.in); got != tc.want {
			t.Errorf("isFenceLine(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
