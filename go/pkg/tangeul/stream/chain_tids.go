//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what chainTIDs — recover the n node Edge Ids of a priority chain from its first n-1 expanded edges
package stream

import tangine "github.com/geul-org/gogeul/pkg/toulmin"

// chainTIDs recovers a chain's nodes from its canonical expansion: the first
// n-1 edges are N[0] supersedes N[1] ... N[n-1], so N[0] is their shared
// superseder and N[k] the superseded of edge k-1. rel holds at least n-1 edges.
func chainTIDs(rel []tangine.EdgePacket, n int) []tangine.TID {
	tids := []tangine.TID{tangine.TID(rel[0].Src)}
	for k := 1; k < n; k++ {
		tids = append(tids, tangine.TID(rel[k-1].DstTID))
	}
	return tids
}
