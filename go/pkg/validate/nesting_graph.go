//ff:func feature=tango type=validator control=sequence
//ff:what nestingGraph — TGV-020 nesting depth as a toulmin graph: too deep, except an array element object
package validate

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

// nestingGraph declares the nesting-depth rule of a do or rule argument
// value (DIAGNOSTICS.ko.md TGV-020): containerTooDeep claims a violation and
// arrayElementObject defeats it.
func nestingGraph() *toulmin.Graph {
	g := toulmin.NewGraph("tango:validate:nesting")
	tooDeep := g.Rule(containerTooDeep)
	g.Except(arrayElementObject).Attacks(tooDeep)
	return g
}
