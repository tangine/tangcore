//ff:func feature=tangdown type=engine control=iteration dimension=1
//ff:what onceScope — persist once guards per nested position on the outer execution context
package tangdown

import (
	"github.com/tangine/tangine/go/pkg/tangine"
	"strconv"
)

func onceScope(ctx tangine.Context, key string) (tangine.Context, string) {
	for {
		c, ok := ctx.(*eachContext)
		if !ok {
			return ctx, key
		}
		key += "[" + strconv.Itoa(c.index) + "]"
		ctx = c.parent
	}
}
