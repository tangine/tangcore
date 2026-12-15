//ff:func feature=tango type=validator control=sequence
//ff:what bindingGraph — TGV-007 as a toulmin graph: a node repeats predicate properties, except legacy case-local input
package validate

import (
	"github.com/toulminhq/tangocore/go/internal/check"
)

func bindingGraph(f bindingFact) bool {
	n := f.Node
	return violates(check.CheckingRepeatedproperties, map[string]any{"using": n.Using != nil, "arguments": len(n.Args), "terms": len(n.With), "grounds": len(n.Grounds), "declared": f.Declared})
}
