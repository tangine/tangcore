//ff:type feature=tangdown type=model
//ff:what eachContext — item scope with a parent and position for once guards
package tangdown

import (
	"context"
	"github.com/tangine/tangine/go/pkg/tangine"
)

type eachContext struct {
	context.Context
	*tangine.MapContext
	parent tangine.Context
	index  int
}
