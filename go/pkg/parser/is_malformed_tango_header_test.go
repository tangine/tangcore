//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestIsMalformedTangoHeader — near-miss tango headers are flagged while valid headers and ordinary lines are not
package parser

import "testing"

func TestIsMalformedTangoHeader(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want bool
	}{
		{"## tango:Rules", false}, {"##tango:Rules", true}, {"### tango:Rules", true},
		{"# tango:Rules", true}, {"## Tango:Rules", true}, {"##  tango:Rules", true},
		{"## tango:", true}, {"## tango :X", true}, {"## tangle", false}, {"## tangoX", false},
		{"## Notes", false}, {"tango:Rules", false}, {"", false},
	} {
		if got := isMalformedTangoHeader(tc.in); got != tc.want {
			t.Errorf("isMalformedTangoHeader(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
