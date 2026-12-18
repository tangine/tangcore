//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what caseBodyAnchorsKo — dispatch case-body children and anchor each as a {Cases,[ci,sk,si]} slot
package ko

import (
	"errors"
	"github.com/toulminhq/tangocore/go/pkg/diag"

	"github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
)

// caseBodyAnchorsKo walks a case's non-struck body children, dispatching each via
// caseItemKo (which appends onto c; a statement error is settled by
// trailOrMissKo) and anchoring it as {Cases, [ci, slotKind, slotIdx]} with
// per-kind counters (0 Require · 1 Node · 2 Attack · 3 Exec · 4 Supersede).
// The error of every bad child is collected, as the EN parser does.
func caseBodyAnchorsKo(c *ast.Case, ci int, children []scan.Item, path string) ([]doc.Block, error) {
	var anchors []doc.Block
	var errs []error
	counts := [8]int{}
	started := false
	for _, ch := range children {
		if ch.Struck {
			continue
		}
		if !ch.Ordered {
			if len(ch.Children) > 0 {
				errs = append(errs, errAtKo(path, ch.No, diag.CodeSyntax, "case properties cannot have children"))
				continue
			}
			sk, err := caseProperty(c, ch.Text, ch.No, ch.Col, path, started)
			if err != nil {
				errs = append(errs, err)
			} else if sk == 0 {
				errs = append(errs, orderedBodyKo([]scan.Item{ch}, "사안", path)...)
			} else {
				anchors = append(anchors, doc.Block{Kind: doc.StmtBlock, Span: ch.Span.Doc(), Ref: doc.StmtRef{Sec: toulmin.SectionCases, Path: []int{ci, sk, 0}}})
			}
			continue
		}
		started = true
		supersedeStart := len(c.Supersedes)
		sk, err := caseItemKo(c, ch, path)
		err = trailOrMissKo(ch, err, func(x scan.Item) error {
			_, err := caseItemKo(&ast.Case{}, x, path)
			return err
		}, caseBodyFinalsKo...)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		si := counts[sk]
		if sk == 4 {
			si = supersedeStart
		}
		counts[sk]++
		anchors = append(anchors, doc.Block{Kind: doc.StmtBlock, Span: ch.Span.Doc(), Ref: doc.StmtRef{Sec: toulmin.SectionCases, Path: []int{ci, sk, si}}})
		rates, e := rateAnchorsKO(c, ci, sk, si, ch, path)
		if e != nil {
			errs = append(errs, e)
		} else {
			anchors = append(anchors, rates...)
		}
	}
	return anchors, errors.Join(errs...)
}
