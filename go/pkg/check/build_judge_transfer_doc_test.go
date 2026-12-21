//ff:func feature=check type=test control=iteration dimension=1
//ff:what buildJudgeTransferDoc — the transfer Doc fixture reduced to what validates now: cases that only judge, a require-only endpoint
package check

import (
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// buildJudgeTransferDoc is buildTransferDoc without what the grammar no longer
// accepts: the cases' do/undo/run edges (a case only judges) and the endpoint's
// run (a provides body holds only requires and do statements). A provides do
// statement cannot be stored in a .geul, so the endpoint keeps only its
// requires. The blocks of the dropped statements are removed and the remaining
// spans re-tiled, so it is the CLI tests' clean fixture for check and gen.
func buildJudgeTransferDoc() *doc.Doc {
	d := buildTransferDoc()
	for i := range d.AST.Cases {
		d.AST.Cases[i].Execs = nil
	}
	d.AST.Provides[0].Runs = nil
	var src []byte
	var blocks []doc.Block
	for _, b := range d.Blocks {
		p := b.Ref.Path
		if len(p) == 3 && ((b.Ref.Sec == tangine.SectionCases && p[1] == 3) || (b.Ref.Sec == tangine.SectionProvides && p[1] == 1)) {
			continue
		}
		b.Span = doc.Span{Off: uint32(len(src)), Len: 4}
		src = append(src, '-', '-', '-', '-')
		blocks = append(blocks, b)
	}
	d.Source, d.Blocks = src, blocks
	return d
}
