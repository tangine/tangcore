//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what collectItemAnchors — anchor every non-struck list item (and its descendants) as a StmtBlock
package en

import (
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/codec/scan"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
	"strings"
)

// collectItemAnchors flattens a section's item tree (an explicit stack, order
// irrelevant since mergeProse re-sorts) and emits one single-line StmtBlock per
// non-struck item, its ref from itemRef. Struck items and their subtrees are left
// uncovered for mergeProse to fill as prose.
func collectItemAnchors(items []scan.Item, code tangine.SectionCode, refByLine map[int]doc.StmtRef) ([]doc.Block, error) {
	var anchors []doc.Block
	stack := append([]scan.Item(nil), items...)
	for len(stack) > 0 {
		it := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if it.Struck {
			continue
		}
		// Each headers stay in the source layout. Their children carry the binding.
		if code == tangine.SectionProvides && strings.HasPrefix(it.Text, "for each ") && len(it.Children) > 0 {
			stack = append(stack, it.Children...)
			continue
		}
		ref, err := itemRef(code, it.No, refByLine)
		if err != nil {
			return nil, err
		}
		anchors = append(anchors, doc.Block{Kind: doc.StmtBlock, Span: it.Span.Doc(), Ref: ref})
		stack = append(stack, it.Children...)
	}
	return anchors, nil
}
