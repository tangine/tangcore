//ff:func feature=tango type=util control=iteration dimension=1
//ff:what judgmentOnlyBlocks — test-only: a Doc's blocks without the provides do-statement blocks
package tangeul

import (
	"github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
)

// judgmentOnlyBlocks returns blocks without the StmtBlocks of provides do
// statements (Provides path [ei, 3, si]) — the block-side counterpart of
// judgmentOnly, for comparing an encoder tiling with a judgment-only golden.
func judgmentOnlyBlocks(blocks []doc.Block) []doc.Block {
	out := make([]doc.Block, 0, len(blocks))
	for _, b := range blocks {
		if b.Ref.Sec == toulmin.SectionProvides && len(b.Ref.Path) == 3 && b.Ref.Path[1] == 3 {
			continue
		}
		out = append(out, b)
	}
	return out
}
