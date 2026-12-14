//ff:func feature=tango type=engine control=sequence
//ff:what newScope — seeds a fresh evaluation scope from a ctx and backing
package eval

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

// newScope creates a fresh scope for one top-level rule evaluation.
func newScope(ctx toulmin.Context, backing toulmin.Backing) *scope {
	return &scope{ctx: ctx, backing: backing}
}
