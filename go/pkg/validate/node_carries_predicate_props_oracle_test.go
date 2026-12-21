//ff:func feature=tangdown type=validator control=sequence
//ff:what nodeCarriesPredicateProps — rule: a case node carrying predicate properties (using, with, {…}, grounded on) is a violation
package validate

import "github.com/tangine/tangine/go/pkg/tangine"

// nodeCarriesPredicateProps is the general rule of bindingGraph: predicate
// properties — the host function (using), with terms, rule arguments and
// grounds — belong to the tangdown:Rules declaration, not to a case node. Role,
// weight and level are not predicate properties.
func nodeCarriesPredicateProps(ctx tangine.Context, _ tangine.Backing) (float64, any) {
	v, _ := ctx.Get("fact")
	n := v.(bindingFact).Node
	if n.Using != nil || len(n.With) > 0 || len(n.Args) > 0 || len(n.Grounds) > 0 {
		return 1, nil
	}
	return -1, nil
}
