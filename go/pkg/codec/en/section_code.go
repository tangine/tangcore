//ff:func feature=tangdown type=parser control=selection
//ff:what sectionCode — map a verbatim `## tangdown:<Name>` heading name to its codebook SectionCode
package en

import (
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

// sectionCode maps a scanner Section.Name (the verbatim `## tangdown:<Name>` label)
// to its codebook SectionCode. The seven names match the parser's recognized set;
// ok is false for any other name (a scanner/parser drift the caller reports).
func sectionCode(name string) (tangine.SectionCode, bool) {
	switch name {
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
