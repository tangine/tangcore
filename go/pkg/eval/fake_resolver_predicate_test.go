//ff:func feature=tangdown type=engine control=sequence
//ff:what Predicate — test-Resolver predicate lookup keyed by alias and name
package eval

import "github.com/tangine/tangine/go/pkg/tangine"

// Predicate looks up a predicate function by alias and name.
func (f fakeResolver) Predicate(alias, name string) (func(tangine.Context, tangine.Backing) (float64, any), bool) {
	fn, ok := f.predicates[alias+"\x00"+name]
	return fn, ok
}
