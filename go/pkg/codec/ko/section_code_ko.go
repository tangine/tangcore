//ff:func feature=tangdown type=parser control=selection
//ff:what sectionCodeKo — map a canonical English section name to its codebook SectionCode
package ko

import (
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

// sectionCodeKo maps the canonical English section name (as returned by
// koSectionNames from a Korean `## tangdown:<이름>` heading) to its codebook
// SectionCode. Because the codes are 1..7 in required document order, Encode also
// uses them to enforce section ordering. ok is false for any other name.
func sectionCodeKo(canon string) (tangine.SectionCode, bool) {
	switch canon {
	case "Subject":
		return tangine.SectionSubject, true
	case "See":
		return tangine.SectionSee, true
	case "Definitions":
		return tangine.SectionDefinitions, true
	case "Rules":
		return tangine.SectionRules, true
	case "Cases":
		return tangine.SectionCases, true
	case "Provides":
		return tangine.SectionProvides, true
	case "Internal":
		return tangine.SectionInternal, true
	default:
		return 0, false
	}
}
