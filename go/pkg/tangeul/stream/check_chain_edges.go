//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what checkChainEdges — require a statement's edges to be exactly the pair expansion of the chain nodes
package stream

import (
	"fmt"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

// checkChainEdges requires rel to be the canonical expansion of the chain whose
// nodes are tids: edge k is a supersede edge from tids[i] to tids[j] for the
// k-th pair i < j (walked with one running cursor).
func checkChainEdges(rel []tangine.EdgePacket, tids []tangine.TID) error {
	i, j := 0, 1
	for k, e := range rel {
		if e.Prop != tangine.PropSupersedes || tangine.TID(e.Src) != tids[i] || tangine.TID(e.DstTID) != tids[j] {
			return fmt.Errorf("tangeul/stream: supersede chain edge %d is not node %d supersedes node %d", k, tids[i], tids[j])
		}
		j++
		if j == len(tids) {
			i, j = i+1, i+2
		}
	}
	return nil
}
