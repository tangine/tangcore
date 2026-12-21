//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what matchBodyRefs — index the Line-less Provides/Internal run·check bodies into refByLine
package en

import (
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/codec/scan"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// matchBodyRefs fills refByLine for the Line-less run/check bodies of Provides and
// Internal (their Runs/Checks are `[]string`, README decision 3). It dispatches each
// such section to matchSectionBodies, which walks the scanned body items and assigns
// per-kind slot indices; non-body sections are skipped.
func matchBodyRefs(a *ast.Document, secs []scan.Section, refByLine map[int]doc.StmtRef) error {
	for _, sec := range secs {
		code, ok := sectionCode(sec.Name)
		if !ok || (code != tangine.SectionProvides && code != tangine.SectionInternal) {
			continue
		}
		if err := matchSectionBodies(a, code, sec, refByLine); err != nil {
			return err
		}
	}
	return nil
}
