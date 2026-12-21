//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestIsClockTime — H:MM times of day 0:00–23:59 only
package validate

import "testing"

func TestIsClockTime(t *testing.T) {
	for in, want := range map[string]bool{"7:00": true, "07:30": true, "23:59": true, "24:00": false, "7:60": false, "30s": false, "7:0": false} {
		if got := isClockTime(in); got != want {
			t.Errorf("isClockTime(%q) = %v, want %v", in, got, want)
		}
	}
}
