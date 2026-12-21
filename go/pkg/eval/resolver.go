//ff:type feature=tangdown type=interface
//ff:what Resolver — host lookup of rule predicate functions by alias/name
package eval

import "github.com/tangine/tangine/go/pkg/tangine"

// Resolver resolves the host rule function of a tangdown:Rules declaration
// (“ `n` uses `alias`.`F` “). The bool reports whether the reference
// resolved; an unresolved reference is a compile error, never a runtime lookup.
type Resolver interface {
	Predicate(alias, name string) (func(tangine.Context, tangine.Backing) (float64, any), bool)
}
