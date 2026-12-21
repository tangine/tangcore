//ff:type feature=tangdown type=model
//ff:what scope — runtime evaluation state (ctx, backing)
package eval

import "github.com/tangine/tangine/go/pkg/tangine"

// scope carries the runtime state threaded through compiled closures: the
// evaluation Context and the rule's Backing.
type scope struct {
	ctx     tangine.Context
	backing tangine.Backing
}
