//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what checkChainAt — require Supersedes[si:] to start with the full expansion of the chain head at si
package stream

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// checkChainAt requires the chain head c.Supersedes[si] to name at least three
// nodes and to be followed by exactly its canonical pair expansion (the head
// itself first; Chain only on the head), which is what the reader rebuilds.
func checkChainAt(c *ast.Case, si int) error {
	head := c.Supersedes[si]
	if len(head.Chain) < 3 {
		return fmt.Errorf("tangeul/stream: case %q: supersede chain needs at least 3 names, got %d", c.Name, len(head.Chain))
	}
	want := expandChain(head.Chain)
	if si+len(want) > len(c.Supersedes) {
		return fmt.Errorf("tangeul/stream: case %q: supersede chain %v is missing expanded edges", c.Name, head.Chain)
	}
	for k, w := range want {
		got := c.Supersedes[si+k]
		if got.Superseder != w.Superseder || got.Superseded != w.Superseded || (k > 0 && len(got.Chain) > 0) {
			return fmt.Errorf("tangeul/stream: case %q: supersede chain %v edge %d is not `%s` supersedes `%s`", c.Name, head.Chain, k, w.Superseder, w.Superseded)
		}
	}
	return nil
}
