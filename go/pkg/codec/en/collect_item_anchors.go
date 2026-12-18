//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what collectItemAnchors — anchor every non-struck list item (and its descendants) as a StmtBlock
package en

import (
	"github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
	"strings"
)

// collectItemAnchors flattens a section's item tree (an explicit stack, order
// irrelevant since mergeProse re-sorts) and emits one single-line StmtBlock per
// non-struck item, its ref from itemRef. Struck items and their subtrees are left
// uncovered for mergeProse to fill as prose.
func collectItemAnchors(items []scan.Item, code toulmin.SectionCode, refByLine map[int]doc.StmtRef) ([]doc.Block, error) {
	var anchors []doc.Block
	stack := append([]scan.Item(nil), items...)
	for len(stack) > 0 {
		it := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if it.Struck {
			continue
		}
		// Each headers stay in the source layout. Their children carry the binding.
		if code == toulmin.SectionProvides && strings.HasPrefix(it.Text, "for each ") && len(it.Children) > 0 {
			stack = append(stack, it.Children...)
			continue
		}
		ref, err := itemRef(code, it.No, refByLine)
		if err != nil {
			return nil, err
		}
		if code == toulmin.SectionCases && len(ref.Path) == 3 && ref.Path[1] == 2 {
			slots := map[string]int{"Strengthen": 11, "Weaken": 9, "Recover": 10, "Maximum": 13, "Minimum": 12}
			for _, x := range it.Children {
				word, _, _ := strings.Cut(x.Text, " ")
				if slot := slots[word]; slot != 0 {
					refByLine[x.No] = doc.StmtRef{Sec: code, Path: []int{ref.Path[0], slot, ref.Path[2]}}
				}
			}
		}
		anchors = append(anchors, doc.Block{Kind: doc.StmtBlock, Span: it.Span.Doc(), Ref: ref})
		stack = append(stack, it.Children...)
	}
	return anchors, nil
}
