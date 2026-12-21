//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestMarkerLen — list markers `- ` and `N. ` are measured; look-alikes are not
package diag

import "testing"

func TestMarkerLen(t *testing.T) {
	cases := map[string]int{
		"- a":   2,
		"-\ta":  2,
		"12. a": 4,
		"1.  a": 4,
		"-a":    0,
		"1.a":   0,
		"12 a":  0,
		"abc":   0,
		"x. a":  0,
	}
	for in, want := range cases {
		if got := markerLen(in); got != want {
			t.Errorf("markerLen(%q) = %d, want %d", in, got, want)
		}
	}
}
