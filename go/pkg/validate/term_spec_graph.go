//ff:func feature=tango type=validator control=sequence
//ff:what termSpecGraph — TGV-014 as a toulmin graph: a with term's definition is no Spec, except a list/file or a typed value
package validate

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

// termSpecGraph declares the Spec rule of a rule's with term
// (DIAGNOSTICS.ko.md TGV-014): definitionNotSpec claims a violation, and
// listOrFileDefinition and constWithSpecRef each defeat it.
func termSpecGraph() *toulmin.Graph {
	g := toulmin.NewGraph("tango:validate:term-spec")
	notSpec := g.Rule(definitionNotSpec)
	g.Except(listOrFileDefinition).Attacks(notSpec)
	g.Except(constWithSpecRef).Attacks(notSpec)
	return g
}
