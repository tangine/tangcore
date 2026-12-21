//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what TestTermUndefined — termUndefined holds for its matching fact and not for the other
package validate

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestTermUndefined(t *testing.T) {
	for _, c := range []struct {
		fact any
		want float64
	}{{termFact{Defined: false}, 1}, {termFact{Defined: true}, -1}} {
		ctx := tangine.NewContext()
		ctx.Set("fact", c.fact)
		if got, _ := termUndefined(ctx, nil); got != c.want {
			t.Errorf("termUndefined(%+v) = %v, want %v", c.fact, got, c.want)
		}
	}
}
