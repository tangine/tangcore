//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what splitNodes — separate auxiliary Func nodes from the primary node of a statement
package stream

import (
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

// splitNodes partitions a statement's decoded nodes into materialized Func nodes
// (which carry function references, not AST elements) and primary nodes (at most
// one, the element the statement declares).
func splitNodes(nodes []tangine.NodePacket) (funcNodes, primaries []tangine.NodePacket) {
	for _, n := range nodes {
		if n.Type == tangine.NodeFunc {
			funcNodes = append(funcNodes, n)
		} else {
			primaries = append(primaries, n)
		}
	}
	return funcNodes, primaries
}
