//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what internalAnchorsKo — parse 내부 triggers (head + body) and anchor them
package ko

import (
	"errors"
	"fmt"
	"strings"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/codec/scan"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// internalAnchorsKo parses each non-struck 내부 item into an ast.Internal: the
// trigger head anchors as {Internal, [ii]} and internalBodyAnchorsKo walks the
// run/check body children. A trigger needs a body (internal_body+) of leaf
// statements; every problem is collected — a head that is no trigger head
// (its error settled by trailOrMissKo) is the one problem of its item, as in
// the EN parser. Struck items become prose.
func internalAnchorsKo(a *ast.Document, items []scan.Item, path string) ([]doc.Block, error) {
	var anchors []doc.Block
	var errs []error
	for _, it := range items {
		if it.Struck {
			continue
		}
		in, err := parseInternalHeadKo(it, path)
		if err != nil {
			errs = append(errs, trailOrMissKo(it, err, func(c scan.Item) error {
				if strings.HasPrefix(c.Text, "매") && !strings.HasSuffix(c.Text, "까지") {
					return err // only a whole until clause ends an interval head; one cut short is broken (TGP-014), as EN 'every'
				}
				_, err := parseInternalHeadKo(c, path)
				return err
			}, "발생", "매"))
			continue
		}
		errs = append(errs, needChildrenKo(it, fmt.Sprintf("%q needs at least one nested do statement", it.Text), path))
		errs = append(errs, orderedBodyKo(it.Children, "내부", path)...)
		errs = append(errs, leafChildrenKo(it.Children, path)...)
		ii := len(a.Internals)
		body, err := internalBodyAnchorsKo(&in, ii, it.Children, path)
		errs = append(errs, err)
		anchors = append(anchors, doc.Block{Kind: doc.StmtBlock, Span: it.Span.Doc(), Ref: doc.StmtRef{Sec: tangine.SectionInternal, Path: []int{ii}}})
		anchors = append(anchors, body...)
		a.Internals = append(a.Internals, in)
	}
	return anchors, errors.Join(errs...)
}
