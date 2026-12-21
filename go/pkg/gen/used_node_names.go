//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what usedNodeNames — collects every node name referenced by a case's Attacks
package gen

import "github.com/tangine/tangcore/go/pkg/ast"

// usedNodeNames collects every node name a case's Attacks (as target or
// attacker) actually reference. A node var absent from this set has no
// further statement referencing it and needs a blank-identifier discard to
// avoid a Go "declared and not used" error — e.g. a `checking` node with no
// attached don't edge. A case only judges, so no execution edge uses a node.
func usedNodeNames(c ast.Case) map[string]bool {
	used := make(map[string]bool)
	for _, a := range c.Attacks {
		used[a.Target] = true
		used[a.Attacker] = true
	}
	return used
}
