//ff:func feature=tango type=validator control=sequence
//ff:what intervalGraph — TGV-012 every interval as a toulmin graph: not a positive duration, except a time of day
package validate

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

// intervalGraph declares the `every` interval rule (DIAGNOSTICS.ko.md
// TGV-012): intervalNotPositiveDuration claims a violation and
// intervalIsClockTime defeats it.
func intervalGraph() *toulmin.Graph {
	g := toulmin.NewGraph("tango:validate:interval")
	bad := g.Rule(intervalNotPositiveDuration)
	g.Except(intervalIsClockTime).Attacks(bad)
	return g
}
