//ff:type feature=tango type=model
//ff:what scope — runtime evaluation state (ctx, backing)
package eval

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

// scope carries the runtime state threaded through compiled closures: the
// evaluation Context and the rule's Backing.
type scope struct {
	ctx     toulmin.Context
	backing toulmin.Backing
}
