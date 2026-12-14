//ff:func feature=tango type=engine control=iteration dimension=1
//ff:what onceScope — persist once guards per nested position on the outer execution context
package tango

import (
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
	"strconv"
)

func onceScope(ctx toulmin.Context, key string) (toulmin.Context, string) {
	for {
		c, ok := ctx.(*eachContext)
		if !ok {
			return ctx, key
		}
		key += "[" + strconv.Itoa(c.index) + "]"
		ctx = c.parent
	}
}
