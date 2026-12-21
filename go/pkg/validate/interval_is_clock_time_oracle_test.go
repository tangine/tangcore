//ff:func feature=tangdown type=validator control=sequence
//ff:what intervalIsClockTime — exception: a time of day (7:00) is a valid every schedule
package validate

import "github.com/tangine/tangine/go/pkg/tangine"

// intervalIsClockTime is the exception of intervalGraph: a time of day
// (`7:00`) is valid TANGEUL. Its own exception — gen does not support it — is
// a warning, TGL-004 (clockScheduleWarnings), not part of this judgment.
func intervalIsClockTime(ctx tangine.Context, _ tangine.Backing) (float64, any) {
	v, _ := ctx.Get("fact")
	if isClockTime(v.(string)) {
		return 1, nil
	}
	return -1, nil
}
