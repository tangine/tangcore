//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestIntervalProblem — time of day and positive durations pass; garbage and non-positive durations are refused
package validate

import "testing"

func TestIntervalProblem(t *testing.T) {
	for in, want := range map[string]string{
		"7:00":   "",
		"1hour":  "",
		"banana": "is neither a duration (e.g. 30s, 1hour) nor a time of day (e.g. 7:00)",
		"0s":     "must be positive",
		"-5s":    "must be positive",
	} {
		if got := intervalProblem(in); got != want {
			t.Errorf("intervalProblem(%q) = %q, want %q", in, got, want)
		}
	}
}
