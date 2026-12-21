//ff:func feature=tangdown type=parser control=sequence
//ff:what sectionOrderKo — resolve a KO section header's code and check it is known, unique, and in order
package ko

import (
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/diag"

	"github.com/tangine/tangcore/go/pkg/codec/scan"
)

// sectionOrderKo maps sec's Korean header to its SectionCode and checks it
// against first (the header line of each code seen so far) and maxCode, the
// highest code seen: an unknown name, a repeated section, or a section after a
// later one is an error at the header line, worded like the EN parser.
func sectionOrderKo(sec scan.Section, first map[tangine.SectionCode]int, maxCode tangine.SectionCode, path string) (tangine.SectionCode, error) {
	canon, ok := koSectionNames(sec.Name)
	if !ok {
		return 0, errAtKo(path, sec.HeaderNo, diag.CodeUnknownSection, "unknown tangdown section: %q", sec.Name)
	}
	code, _ := sectionCodeKo(canon)
	if line, dup := first[code]; dup {
		return 0, errAtKo(path, sec.HeaderNo, diag.CodeDuplicateSection, "duplicate tangdown:%s section (first declared at line %d)", sec.Name, line)
	}
	if code < maxCode {
		return 0, errAtKo(path, sec.HeaderNo, diag.CodeSectionOrder, "tangdown:%s appears out of order", sec.Name)
	}
	return code, nil
}
