//ff:type feature=tango type=model
//ff:what eachContext — item scope with a parent and position for once guards
package tango

import (
	"context"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

type eachContext struct {
	context.Context
	*toulmin.MapContext
	parent toulmin.Context
	index  int
}
