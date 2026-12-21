//ff:func feature=tangdown type=engine control=selection
//ff:what Predicate — resolves a bare predicate to a sibling doc rule, else the host
package eval

import "github.com/tangine/tangine/go/pkg/tangine"

// Predicate resolves a bare (alias-less) function name to the compiled sibling
// document rule of that name when one exists, wrapping it to run in a fresh
// scope. Alias-qualified or non-rule references delegate to the host Resolver.
func (d docResolver) Predicate(alias, name string) (func(tangine.Context, tangine.Backing) (float64, any), bool) {
	if alias == "" && d.ruleSet[name] {
		nm := name
		return func(ctx tangine.Context, backing tangine.Backing) (float64, any) {
			return d.compiled[nm](newScope(ctx, backing))
		}, true
	}
	if d.host == nil {
		return nil, false
	}
	return d.host.Predicate(alias, name)
}
