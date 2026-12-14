//ff:type feature=tango type=model
//ff:what fakeResolver — test Resolver backed by a name-keyed predicate map
package eval

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

// fakeResolver is a test Resolver: it keys predicate functions by
// "alias\x00name" so both bare and alias-qualified lookups are exercised.
type fakeResolver struct {
	predicates map[string]func(toulmin.Context, toulmin.Backing) (float64, any)
}
