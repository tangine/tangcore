//ff:func feature=tango type=validator control=sequence
//ff:what bindingGraph — TGV-007 as a toulmin graph: a node repeats predicate properties, except legacy case-local input
package validate

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

// bindingGraph declares the rule-binding rule (DIAGNOSTICS.ko.md TGV-007):
// nodeCarriesPredicateProps claims a violation and legacyCaseLocalProps
// defeats it.
func bindingGraph() *toulmin.Graph {
	g := toulmin.NewGraph("tango:validate:binding")
	carries := g.Rule(nodeCarriesPredicateProps)
	g.Except(legacyCaseLocalProps).Attacks(carries)
	return g
}
