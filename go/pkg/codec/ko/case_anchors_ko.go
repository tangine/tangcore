//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what caseAnchorsKo — parse 사안 cases (head + body) and anchor them
package ko

import (
	"errors"
	"strings"

	"github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
)

// caseAnchorsKo parses each non-struck 사안 item into an ast.Case: the head anchors
// as {Cases, [ci]} and caseBodyAnchorsKo walks the body children, each of which is
// a leaf (leafChildrenKo). Problems are collected per case; a head that is no
// case head (its error settled by trailOrMissKo) is the one problem of its
// item, as in the EN parser. Struck items are left
// for mergeProseKo to cover as prose.
func caseAnchorsKo(a *ast.Document, items []scan.Item, path string) ([]doc.Block, error) {
	var anchors []doc.Block
	var errs []error
	for _, it := range items {
		if it.Struck {
			continue
		}
		c, err := caseHeadKo(it, path)
		if err != nil {
			errs = append(errs, trailOrMissKo(it, err, func(x scan.Item) error {
				_, err := caseHeadKo(x, path)
				return err
			}, "경우에", "정하라"))
			continue
		}
		if strings.HasSuffix(strings.TrimSpace(it.Text), "정하라") {
			errs = append(errs, noChildrenKo(it, path))
			i := len(a.AbstractCases)
			a.AbstractCases = append(a.AbstractCases, c)
			anchors = append(anchors, doc.Block{Kind: doc.StmtBlock, Span: it.Span.Doc(), Ref: doc.StmtRef{Sec: toulmin.SectionCases, Path: []int{i, 0}}})
			continue
		}
		errs = append(errs, orderedBodyKo(it.Children, "사안", path)...)
		errs = append(errs, leafChildrenKo(it.Children, path)...)
		ci := len(a.Cases)
		body, err := caseBodyAnchorsKo(&c, ci, it.Children, path)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		anchors = append(anchors, doc.Block{Kind: doc.StmtBlock, Span: it.Span.Doc(), Ref: doc.StmtRef{Sec: toulmin.SectionCases, Path: []int{ci}}})
		anchors = append(anchors, body...)
		a.Cases = append(a.Cases, c)
	}
	return anchors, errors.Join(errs...)
}
