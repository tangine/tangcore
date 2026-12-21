//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestIsIntervalToken — clock times, durations and the tokens that are neither
package parser

import "testing"

// TestIsIntervalToken covers every branch of isIntervalToken.
func TestIsIntervalToken(t *testing.T) {
	cases := map[string]bool{
		"7:00":  true,
		"07:30": true,
		":00":   false,
		"123:0": false,
		"a:00":  false,
		"7:0a":  false,
		"":      false,
		"m5":    false,
		"1h30m": true,
		"1.5s":  true,
		"5-s":   false,
	}
	for in, want := range cases {
		if got := isIntervalToken(in); got != want {
			t.Errorf("isIntervalToken(%q) = %v, want %v", in, got, want)
		}
	}
}
