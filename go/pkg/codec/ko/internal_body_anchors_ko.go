//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what internalBodyAnchorsKo — dispatch internal-body do children to {Internal,[ii,3,si]}
package ko

import (
	"errors"
	"fmt"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/codec/scan"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// internalBodyAnchorsKo walks an internal trigger's non-struck body children —
// each a do statement (bodyItemKo, which rejects 진행한다·판정한다·되돌린다; a
// statement error is settled by trailOrMissKo) — appending each onto in.Execs
// and anchoring it as {Internal, [ii, 3, si]}. The error of every bad child
// is collected, as the EN parser does.
func internalBodyAnchorsKo(in *ast.Internal, ii int, children []scan.Item, path string) ([]doc.Block, error) {
	var anchors []doc.Block
	var errs []error
	owner := fmt.Sprintf("내부 %d행", in.Line)
	for _, ch := range children {
		if ch.Struck {
			continue
		}
		exec, err := bodyItemKo(ch, owner, path)
		err = trailOrMissKo(ch, err, func(x scan.Item) error {
			_, err := bodyItemKo(x, owner, path)
			return err
		}, bodyFinalsKo...)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		in.Execs = append(in.Execs, exec)
		anchors = append(anchors, doc.Block{Kind: doc.StmtBlock, Span: ch.Span.Doc(), Ref: doc.StmtRef{Sec: tangine.SectionInternal, Path: []int{ii, 3, len(in.Execs) - 1}}})
	}
	return anchors, errors.Join(errs...)
}
