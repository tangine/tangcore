//ff:func feature=tango type=validator control=sequence
//ff:what nodeCarriesPredicateProps — rule: a case node carrying predicate properties (using, with, {…}, grounded on) is a violation
package validate

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

// nodeCarriesPredicateProps is the general rule of bindingGraph: predicate
// properties — the host function (using), with terms, rule arguments and
// grounds — belong to the tango:Rules declaration, not to a case node. Role,
// weight and level are not predicate properties.
func nodeCarriesPredicateProps(ctx toulmin.Context, _ toulmin.Backing) (float64, any) {
	v, _ := ctx.Get("fact")
	n := v.(bindingFact).Node
	if n.Using != nil || len(n.With) > 0 || len(n.Args) > 0 || len(n.Grounds) > 0 {
		return 1, nil
	}
	return -1, nil
}
