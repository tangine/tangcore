//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what definitionAnchorsKo — parse 정의 entries and anchor heads and struct fields
package ko

import (
	"errors"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/codec/scan"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// definitionAnchorsKo parses each non-struck 정의 item into an ast.Definition and
// anchors the head line as {Definitions, [di]}; a struct definition's field children
// are anchored by definitionFieldAnchorsKo. Nesting is checked by
// definitionChildrenKo and every problem is collected. Struck items become prose.
func definitionAnchorsKo(a *ast.Document, items []scan.Item, path string) ([]doc.Block, error) {
	var anchors []doc.Block
	var errs []error
	for _, it := range items {
		if it.Struck {
			continue
		}
		def, err := defItemKo(it, path)
		err = trailOrMissKo(it, err, func(c scan.Item) error {
			_, err := defItemKo(c, path)
			return err
		}, "뜻한다", "읽는다")
		if err != nil {
			errs = append(errs, err)
			continue
		}
		errs = append(errs, definitionChildrenKo(def, it, path)...)
		di := len(a.Defs)
		a.Defs = append(a.Defs, def)
		anchors = append(anchors, doc.Block{Kind: doc.StmtBlock, Span: it.Span.Doc(), Ref: doc.StmtRef{Sec: tangine.SectionDefinitions, Path: []int{di}}})
		if def.Kind == ast.StructDef {
			anchors = append(anchors, definitionFieldAnchorsKo(di, it.Children)...)
		}
	}
	return anchors, errors.Join(errs...)
}
