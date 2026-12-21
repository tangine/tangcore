//ff:func feature=tangdown type=validator control=sequence
//ff:what legacyCaseLocalProps — exception: without a same-name rule declaration, case-local predicate properties are legacy input
package validate

import "github.com/tangine/tangine/go/pkg/tangine"

// legacyCaseLocalProps is the exception of bindingGraph: a node with no
// same-name tangdown:Rules declaration may still carry its predicate properties
// (migration input of older documents). When a same-name declaration exists
// the exception does not hold, so the properties are repeated — an error.
func legacyCaseLocalProps(ctx tangine.Context, _ tangine.Backing) (float64, any) {
	v, _ := ctx.Get("fact")
	if !v.(bindingFact).Declared {
		return 1, nil
	}
	return -1, nil
}
