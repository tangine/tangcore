//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what TestIntervalIsClockTime — intervalIsClockTime holds for its matching fact and not for the other
package validate

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestIntervalIsClockTime(t *testing.T) {
	for _, c := range []struct {
		fact any
		want float64
	}{{"7:00", 1}, {"30s", -1}} {
		ctx := tangine.NewContext()
		ctx.Set("fact", c.fact)
		if got, _ := intervalIsClockTime(ctx, nil); got != c.want {
			t.Errorf("intervalIsClockTime(%+v) = %v, want %v", c.fact, got, c.want)
		}
	}
}
