//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what detectNameCycles — deterministic DFS reporting every independent cycle of a named-edge graph once
package validate

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// detectNameCycles runs a 3-color DFS over edges (name -> reachable names),
// starting roots in the given declaration order (then any remaining edge
// source, sorted), so the same document always yields the same diagnostics.
// Every back edge found is one independent cycle and is reported exactly once
// as "<label> cycle detected at "<re-entry>": "a" -> "b" -> "a"", at the
// re-entry name's declaration (spanOf). A cycle is never reported again from a
// second entry point because finished names are not re-walked.
func detectNameCycles(path, label string, order []string, edges map[string][]string, spanOf func(string) ast.Span) []error {
	s := &cycleSearch{edges: edges, state: make(map[string]int), seen: make(map[string]bool)}
	for _, name := range cycleRootOrder(order, edges) {
		if s.state[name] == 0 {
			s.visit(name)
		}
	}
	errs := make([]error, 0, len(s.cycles))
	for _, cyc := range s.cycles {
		errs = append(errs, errAt(path, spanOf(cyc[0]), diag.CodeCycle, "%s cycle detected at %q: %s", label, cyc[0], formatCyclePath(cyc)))
	}
	return errs
}
