//ff:func feature=tangdown type=codegen control=sequence
//ff:what normalizeInterval — parses a tangdown interval into a positive time.Duration, or errors
package gen

import (
	"fmt"
	"strings"
	"time"
)

// normalizeInterval parses a tangdown interval like "30s" or "1hour" into a
// time.Duration, expanding the handful of word-suffixes tangdown allows
// (hour/hours/minute/minutes/second/seconds) that time.ParseDuration
// itself doesn't accept. Anything else — a clock-of-day schedule like
// "7:00", which isn't a duration at all, or garbage — is an "unsupported
// interval" error, and so is a zero or negative duration (a ticker needs a
// positive period). gen refuses such a document rather than guessing.
func normalizeInterval(s string) (time.Duration, error) {
	r := strings.NewReplacer("hours", "h", "hour", "h", "minutes", "m", "minute", "m", "seconds", "s", "second", "s")
	d, err := time.ParseDuration(r.Replace(s))
	if err != nil {
		return 0, fmt.Errorf("unsupported interval %q: want a duration such as 30s, 5minutes, 1hour (time-of-day schedules are not supported by gen)", s)
	}
	if d <= 0 {
		return 0, fmt.Errorf("interval %q must be positive", s)
	}
	return d, nil
}
