//ff:func feature=tango type=engine control=sequence
//ff:what newScope — seeds a fresh evaluation scope from a ctx and specs
package eval

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

// newScope creates a fresh scope for one top-level rule evaluation.
func newScope(ctx toulmin.Context, specs toulmin.Specs) *scope {
	return &scope{ctx: ctx, specs: specs}
}
