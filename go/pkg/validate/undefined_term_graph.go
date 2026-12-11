//ff:func feature=tango type=validator control=sequence
//ff:what undefinedTermGraph — TGV-013 as a toulmin graph: an undefined with term
package validate

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

// undefinedTermGraph declares the undefined-term rule (DIAGNOSTICS.ko.md
// TGV-013): termUndefined claims a violation.
func undefinedTermGraph() *toulmin.Graph {
	g := toulmin.NewGraph("tango:validate:undefined-term")
	g.Rule(termUndefined)
	return g
}
