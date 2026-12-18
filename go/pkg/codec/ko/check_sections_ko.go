//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what checkSectionsKo — stop at the first unknown, duplicate, or out-of-order KO section header
package ko

import (
	"github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/toulminhq/tangocore/go/pkg/diag"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

// checkSectionsKo checks the section headers in document order and returns the
// first structural error (sectionOrderKo). Like the EN parser, a section
// structure error stops encoding before any statement is parsed.
func checkSectionsKo(secs []scan.Section, path string) error {
	first := map[toulmin.SectionCode]int{}
	maxCode := toulmin.SectionCode(0)
	seenSystems := false
	for _, sec := range secs {
		if sec.Name == "시스템" {
			if seenSystems {
				return errAtKo(path, sec.HeaderNo, diag.CodeDuplicateSection, "duplicate tango:시스템")
			}
			if maxCode > toulmin.SectionCases {
				return errAtKo(path, sec.HeaderNo, diag.CodeSectionOrder, "시스템 must precede 업무")
			}
			seenSystems = true
			maxCode = toulmin.SectionCases
			continue
		}
		if seenSystems && sec.Name == "사안" {
			return errAtKo(path, sec.HeaderNo, diag.CodeSectionOrder, "사안 must precede 시스템")
		}
		code, err := sectionOrderKo(sec, first, maxCode, path)
		if err != nil {
			return err
		}
		first[code] = sec.HeaderNo
		maxCode = code
	}
	return nil
}
