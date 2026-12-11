//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what providesAnchorsKo — parse 업무 endpoints (head + body) and anchor them
package ko

import (
	"errors"
	"fmt"

	"github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/toulminhq/tango/go/pkg/ast"
	"github.com/toulminhq/tango/go/pkg/codec/scan"
	"github.com/toulminhq/tango/go/pkg/tangeul/doc"
)

// providesAnchorsKo parses each non-struck 업무 item into an ast.Endpoint: the head
// anchors as {Provides, [ei]} and endpointBodyAnchorsKo walks the body children.
// An endpoint needs a body (provides_body+) of leaf statements; every problem is
// collected — a head that is no endpoint head (its error settled by
// trailOrMissKo) is the one problem of its item, as in the EN parser. Struck items become prose via mergeProseKo.
func providesAnchorsKo(a *ast.Document, items []scan.Item, path string) ([]doc.Block, error) {
	var anchors []doc.Block
	var errs []error
	for _, it := range items {
		if it.Struck {
			continue
		}
		ep, err := endpointHeadKo(it, path)
		if err != nil {
			errs = append(errs, trailOrMissKo(it, err, func(c scan.Item) error {
				_, err := endpointHeadKo(c, path)
				return err
			}, "한다면"))
			continue
		}
		errs = append(errs, needChildrenKo(it, fmt.Sprintf("%q needs at least one nested item (`이름` 은 필수다, or a do statement)", it.Text), path))
		errs = append(errs, orderedBodyKo(it.Children, "업무", path)...)
		errs = append(errs, leafChildrenKo(it.Children, path)...)
		ei := len(a.Provides)
		body, err := endpointBodyAnchorsKo(&ep, ei, it.Children, path)
		errs = append(errs, err)
		anchors = append(anchors, doc.Block{Kind: doc.StmtBlock, Span: it.Span.Doc(), Ref: doc.StmtRef{Sec: toulmin.SectionProvides, Path: []int{ei}}})
		anchors = append(anchors, body...)
		a.Provides = append(a.Provides, ep)
	}
	return anchors, errors.Join(errs...)
}
