//ff:func feature=tangdown type=util control=sequence
//ff:what normalizeInterval — parses a tangdown interval into a time.Duration (mirror of gen's parse; see goIdentMirrorNote)
package validate

import (
	"strings"
	"time"
)

// normalizeInterval parses a tangdown interval like "30s" or "1hour" into a
// time.Duration, expanding the handful of word-suffixes tangdown allows
// (hour/hours/minute/minutes/second/seconds) that time.ParseDuration
// itself doesn't accept. A clock-of-day schedule like "7:00" isn't a
// duration at all and is reported as ok=false; intervalProblem accepts it
// separately as a (gen-unsupported) time of day.
func normalizeInterval(s string) (time.Duration, bool) {
	r := strings.NewReplacer("hours", "h", "hour", "h", "minutes", "m", "minute", "m", "seconds", "s", "second", "s")
	norm := r.Replace(s)
	d, err := time.ParseDuration(norm)
	if err != nil {
		return 0, false
	}
	return d, true
}
