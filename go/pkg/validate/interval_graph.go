//ff:func feature=tangdown type=validator control=sequence
//ff:what intervalGraph — TGV-012 every interval as a tangine graph: not a positive duration, except a time of day
package validate

import (
	"github.com/tangine/tangcore/go/internal/check"
)

func intervalGraph(f string) bool {
	length, ok := normalizeInterval(f)
	return violates(check.CheckingInvalidinterval, map[string]any{"length": int64(length), "duration": ok, "clock": isClockTime(f)})
}
