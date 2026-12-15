//ff:func feature=tango type=util control=iteration dimension=1
//ff:what checkCaseChains — check every supersede chain head of one case against its expansion
package stream

import "github.com/toulminhq/tangocore/go/pkg/ast"

// checkCaseChains checks, for each supersede edge carrying Chain (a chain
// head), that the case's Supersedes from that index on hold the chain's
// canonical pair expansion (checkChainAt).
func checkCaseChains(c *ast.Case) error {
	for si := range c.Supersedes {
		if len(c.Supersedes[si].Chain) == 0 {
			continue
		}
		if err := checkChainAt(c, si); err != nil {
			return err
		}
	}
	return nil
}
