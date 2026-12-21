//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what TestLegacyCaseLocalProps — legacyCaseLocalProps holds for its matching fact and not for the other
package validate

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestLegacyCaseLocalProps(t *testing.T) {
	for _, c := range []struct {
		fact any
		want float64
	}{{bindingFact{Declared: false}, 1}, {bindingFact{Declared: true}, -1}} {
		ctx := tangine.NewContext()
		ctx.Set("fact", c.fact)
		if got, _ := legacyCaseLocalProps(ctx, nil); got != c.want {
			t.Errorf("legacyCaseLocalProps(%+v) = %v, want %v", c.fact, got, c.want)
		}
	}
}
