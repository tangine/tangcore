//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestIsMalformedTangdownHeader — near-miss tangdown headers are flagged while valid headers and ordinary lines are not
package parser

import "testing"

func TestIsMalformedTangdownHeader(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want bool
	}{
		{"## tangdown:Rules", false}, {"##tangdown:Rules", true}, {"### tangdown:Rules", true},
		{"# tangdown:Rules", true}, {"## Tangdown:Rules", true}, {"##  tangdown:Rules", true},
		{"## tangdown:", true}, {"## tangdown :X", true}, {"## tangle", false}, {"## tangdownX", false},
		{"## Notes", false}, {"tangdown:Rules", false}, {"", false},
	} {
		if got := isMalformedTangdownHeader(tc.in); got != tc.want {
			t.Errorf("isMalformedTangdownHeader(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
