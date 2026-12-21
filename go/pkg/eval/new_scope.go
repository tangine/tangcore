//ff:func feature=tangdown type=engine control=sequence
//ff:what newScope — seeds a fresh evaluation scope from a ctx and backing
package eval

import "github.com/tangine/tangine/go/pkg/tangine"

// newScope creates a fresh scope for one top-level rule evaluation.
func newScope(ctx tangine.Context, backing tangine.Backing) *scope {
	return &scope{ctx: ctx, backing: backing}
}
