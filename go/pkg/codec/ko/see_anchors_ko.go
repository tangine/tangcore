//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what seeAnchorsKo — parse 참조 statements into a.Sees and anchor each as {See, [i]}
package ko

import (
	"errors"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/codec/scan"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// seeAnchorsKo parses each non-struck 참조 item into an ast.See appended onto
// a.Sees and anchors it as a StmtBlock with ref {See, [i]}, where i counts only the
// non-struck (parsed) declarations. A 참조 statement takes no nested items; every
// problem is collected. Struck items become prose via mergeProseKo.
func seeAnchorsKo(a *ast.Document, items []scan.Item, path string) ([]doc.Block, error) {
	var anchors []doc.Block
	var errs []error
	for _, it := range items {
		if it.Struck {
			continue
		}
		see, err := seeItemKo(it, path)
		err = trailOrMissKo(it, err, func(c scan.Item) error {
			_, err := seeItemKo(c, path)
			return err
		}, "참조한다")
		errs = append(errs, err, noChildrenKo(it, path))
		if err != nil {
			continue
		}
		anchors = append(anchors, doc.Block{Kind: doc.StmtBlock, Span: it.Span.Doc(), Ref: doc.StmtRef{Sec: tangine.SectionSee, Path: []int{len(a.Sees)}}})
		a.Sees = append(a.Sees, see)
	}
	return anchors, errors.Join(errs...)
}
