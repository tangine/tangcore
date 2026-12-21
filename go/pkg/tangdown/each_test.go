//ff:func feature=tangdown type=engine control=sequence
//ff:what TestEach — verify per-item context, replay guards and error propagation
package tangdown

import (
	"errors"
	"github.com/tangine/tangine/go/pkg/tangine"
	"testing"
)

func TestEach(t *testing.T) {
	ctx := tangine.NewContext()
	ctx.Set("xs", []int{1, 2, 3})
	ctx.Set("x", 0)
	stop := errors.New("stop")
	sum := 0
	body := func(c tangine.Context) error {
		if OnceDone(c, "key") {
			return nil
		}
		x, _ := c.Get("x")
		sum += x.(int)
		OnceMark(c, "key")
		if x == 2 {
			return stop
		}
		return nil
	}
	if err := Each(ctx, "xs", "x", body); !errors.Is(err, stop) || sum != 3 {
		t.Fatal(err, sum)
	}
	if err := Each(ctx, "xs", "x", body); err != nil || sum != 6 {
		t.Fatal(err, sum)
	}
	if x, _ := ctx.Get("x"); x != 0 {
		t.Fatal(x)
	}
	if Each(ctx, "x", "x", body) == nil {
		t.Fatal("scalar accepted")
	}
}
