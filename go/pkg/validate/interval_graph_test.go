//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what TestIntervalGraph — a non-positive or unreadable interval violates, except a time of day
package validate

import "testing"

func TestIntervalGraph(t *testing.T) {
	cases := map[string]bool{"30s": false, "1hour": false, "7:00": false, "0s": true, "-1s": true, "soon": true, "25:00": true}
	for in, want := range cases {
		if got := violates(intervalGraph(), in); got != want {
			t.Errorf("violates(%q) = %v, want %v", in, got, want)
		}
	}
}
