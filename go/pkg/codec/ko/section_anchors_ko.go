//ff:func feature=tangdown type=parser control=selection
//ff:what sectionAnchorsKo — dispatch a section's items to its per-section anchor walker
package ko

import (
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/codec/scan"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// sectionAnchorsKo dispatches one section's scanned items to the per-section walker
// for its codebook SectionCode, each of which parses the items into the Document and
// returns the section's StmtBlock anchors.
func sectionAnchorsKo(a *ast.Document, code tangine.SectionCode, items []scan.Item, path string) ([]doc.Block, error) {
	switch code {
	case tangine.SectionSubject:
		return subjectAnchorsKo(a, items, path)
	case tangine.SectionSee:
		return seeAnchorsKo(a, items, path)
	case tangine.SectionDefinitions:
		return definitionAnchorsKo(a, items, path)
	case tangine.SectionRules:
		return ruleAnchorsKo(a, items, path)
	case tangine.SectionCases:
		return caseAnchorsKo(a, items, path)
	case tangine.SectionProvides:
		return providesAnchorsKo(a, items, path)
	default:
		return internalAnchorsKo(a, items, path)
	}
}
