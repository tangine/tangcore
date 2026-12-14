//ff:type feature=tango type=interface
//ff:what Resolver — host lookup of rule predicate functions by alias/name
package eval

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

// Resolver resolves the host rule function of a tango:Rules declaration
// (“ `n` uses `alias`.`F` “). The bool reports whether the reference
// resolved; an unresolved reference is a compile error, never a runtime lookup.
type Resolver interface {
	Predicate(alias, name string) (func(toulmin.Context, toulmin.Backing) (float64, any), bool)
}
