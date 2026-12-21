//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what TestContainerTooDeep — containerTooDeep holds for its matching fact and not for the other
package validate

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestContainerTooDeep(t *testing.T) {
	for _, c := range []struct {
		fact any
		want float64
	}{{nestingFact{Depth: 3}, 1}, {nestingFact{Depth: 2}, -1}} {
		ctx := tangine.NewContext()
		ctx.Set("fact", c.fact)
		if got, _ := containerTooDeep(ctx, nil); got != c.want {
			t.Errorf("containerTooDeep(%+v) = %v, want %v", c.fact, got, c.want)
		}
	}
}
