//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what deferChain — give the chain head at Supersedes[si] of case ci its Chain names from node Edge Ids
package stream

import tangine "github.com/geul-org/gogeul/pkg/toulmin"

// deferChain sets the chain head's Chain to one slot per node and fills each
// slot with its node's name through deferName.
func deferChain(d *dec, ci, si int, tids []tangine.TID) {
	d.ast.Cases[ci].Supersedes[si].Chain = make([]string, len(tids))
	for k, tid := range tids {
		deferName(d, tid, "supersede chain", func(n string) { d.ast.Cases[ci].Supersedes[si].Chain[k] = n })
	}
}
