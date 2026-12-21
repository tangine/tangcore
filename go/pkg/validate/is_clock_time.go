//ff:func feature=tangdown type=util control=sequence
//ff:what isClockTime — whether an every interval is a time-of-day schedule such as 7:00
package validate

import "regexp"

// clockTimeRe matches an H:MM / HH:MM time of day, 0:00 through 23:59.
var clockTimeRe = regexp.MustCompile(`^([01]?[0-9]|2[0-3]):[0-5][0-9]$`)

// isClockTime reports whether s is a time-of-day schedule (TANGEUL.en.md
// §Internal: `every 7:00`), which the language allows but gen does not
// support.
func isClockTime(s string) bool {
	return clockTimeRe.MatchString(s)
}
