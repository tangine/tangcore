//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what subjectAnchorsKo — parse the single 주제 statement and anchor it as {Subject}
package ko

import (
	"errors"

	"github.com/tangine/tangcore/go/pkg/diag"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/codec/scan"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// subjectAnchorsKo parses each non-struck 주제 item into a.Package and a.Subject and anchors it as
// a StmtBlock with the position-assigned ref {Subject, nil} (Subject has no Line).
// The section holds exactly one statement and it takes no nested items; every
// problem is collected. Struck items are left for mergeProseKo to cover as prose.
func subjectAnchorsKo(a *ast.Document, items []scan.Item, path string) ([]doc.Block, error) {
	var anchors []doc.Block
	var errs []error
	seen := false
	for _, it := range items {
		if it.Struck {
			continue
		}
		if seen {
			errs = append(errs, errAtKo(path, it.No, diag.CodeRequiredSection, "tangdown:주제 takes exactly one item ('이 문서는 `패키지` 의 `이름` 이다'), found another: %q", it.Text))
			continue
		}
		seen = true
		err := trailOrMissKo(it, subjectItemKo(a, it, path), func(c scan.Item) error {
			return subjectItemKo(&ast.Document{}, c, path)
		}, "이다")
		errs = append(errs, err, noChildrenKo(it, path))
		if err != nil {
			continue
		}
		anchors = append(anchors, doc.Block{Kind: doc.StmtBlock, Span: it.Span.Doc(), Ref: doc.StmtRef{Sec: tangine.SectionSubject}})
	}
	return anchors, errors.Join(errs...)
}
