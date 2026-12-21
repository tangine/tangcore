//ff:type feature=tangdown type=model
//ff:what fakeResolver — test Resolver backed by a name-keyed predicate map
package eval

import "github.com/tangine/tangine/go/pkg/tangine"

// fakeResolver is a test Resolver: it keys predicate functions by
// "alias\x00name" so both bare and alias-qualified lookups are exercised.
type fakeResolver struct {
	predicates map[string]func(tangine.Context, tangine.Backing) (float64, any)
}
