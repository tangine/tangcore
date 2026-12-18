//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what collectAnchorsKo — walk the KO sections, parsing the AST and building header/statement anchors
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
)

// collectAnchorsKo walks the scanned `## tango:` sections in document order
// (already checked by checkSectionsKo), mapping each Korean heading to its
// codebook code. It emits a SectionBlock per heading, reports structural item
// problems (sectionDiagsKo), and delegates item parsing/anchoring to
// sectionAnchorsKo, which fills the Document. Every item diagnostic is collected
// with its line and returned joined; an unknown section is skipped here.
func collectAnchorsKo(a *ast.Document, secs []scan.Section, path string) ([]doc.Block, error) {
	var anchors []doc.Block
	var errs []error
	for _, sec := range secs {
		if sec.Name == "시스템" {
			items, _ := scan.ScanItems(sec.Lines)
			errs = append(errs, sectionDiagsKo(sec, items, path)...)
			systems, err := parseSystems(items, path, sec.HeaderNo)
			errs = append(errs, err)
			a.Systems = systems
			continue
		}
		canon, ok := koSectionNames(sec.Name)
		if !ok {
			continue
		}
		code, _ := sectionCodeKo(canon)
		anchors = append(anchors, doc.Block{Kind: doc.SectionBlock, Span: sec.HeaderSpan.Doc(), Ref: doc.StmtRef{Sec: code}})
		items, _ := scan.ScanItems(sec.Lines)
		errs = append(errs, sectionDiagsKo(sec, items, path)...)
		sub, err := sectionAnchorsKo(a, code, items, path)
		errs = append(errs, err)
		anchors = append(anchors, sub...)
	}
	return anchors, joinErrorsKo(errs)
}
