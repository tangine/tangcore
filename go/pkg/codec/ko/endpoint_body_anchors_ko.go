//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what endpointBodyAnchorsKo — dispatch endpoint-body children to {Provides,[ei,sk,si]} slots
package ko

import (
	"errors"
	"fmt"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/codec/scan"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// endpointBodyAnchorsKo walks an endpoint's non-struck body children — a require
// (필수다, slotKind 0) or a do statement (한다/쓴다, slotKind 3), parsed by
// bodyChildKo (a statement error settled by trailOrMissKo) — appending each
// onto ep and anchoring it as {Provides, [ei, slotKind, slotIdx]} with per-kind
// counters. The error of every bad child is collected, as the EN parser does.
func endpointBodyAnchorsKo(ep *ast.Endpoint, ei int, children []scan.Item, path string) ([]doc.Block, error) {
	var anchors []doc.Block
	var errs []error
	owner := fmt.Sprintf("업무 %q", ep.Name)
	for _, ch := range children {
		if ch.Struck {
			continue
		}
		if m := eachKo.FindStringSubmatch(ch.Text); m != nil {
			nested, err := eachAnchorsKo(ep, ei, ch, path, m)
			errs = append(errs, err)
			anchors = append(anchors, nested...)
			continue
		}
		errs = append(errs, noChildrenKo(ch, path))
		req, exec, isReq, err := bodyChildKo(ch, owner, path)
		err = trailOrMissKo(ch, err, func(x scan.Item) error {
			_, _, _, err := bodyChildKo(x, owner, path)
			return err
		}, bodyFinalsKo...)
		switch {
		case err != nil:
			errs = append(errs, err)
			continue
		case isReq:
			ep.Requires = append(ep.Requires, req)
			anchors = append(anchors, doc.Block{Kind: doc.StmtBlock, Span: ch.Span.Doc(), Ref: doc.StmtRef{Sec: tangine.SectionProvides, Path: []int{ei, 0, len(ep.Requires) - 1}}})
		default:
			ep.Execs = append(ep.Execs, exec)
			anchors = append(anchors, doc.Block{Kind: doc.StmtBlock, Span: ch.Span.Doc(), Ref: doc.StmtRef{Sec: tangine.SectionProvides, Path: []int{ei, 3, len(ep.Execs) - 1}}})
		}
	}
	return anchors, errors.Join(errs...)
}
