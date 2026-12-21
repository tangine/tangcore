//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what splitEdges — separate label edges from relation edges of a statement
package stream

import (
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

// splitEdges partitions a statement's decoded edges into label edges (node ->
// Text spellings) and relation edges (requires/has/means/do/run/…), the two
// carrying different meaning to the builders.
func splitEdges(edges []tangine.EdgePacket) (labelEdges, rel []tangine.EdgePacket) {
	for _, e := range edges {
		if e.Prop == tangine.PropLabel {
			labelEdges = append(labelEdges, e)
		} else {
			rel = append(rel, e)
		}
	}
	return labelEdges, rel
}
