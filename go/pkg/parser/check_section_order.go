//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what checkSectionOrder — reject unknown, out-of-order, and duplicate tango sections
package parser

import "github.com/toulminhq/tangocore/go/pkg/diag"

// checkSectionOrder verifies every section name is one of the seven known
// sections, that they appear in the required order, and that none appears
// twice (a repeated header would otherwise merge or, for Subject, overwrite).
// The first violation is returned: the section structure is wrong, so going
// on to parse items would only add noise.
func checkSectionOrder(secs []section, path string) error {
	maxOrder := -1
	firstLine := map[string]int{}
	for _, sec := range secs {
		idx, ok := sectionOrderIndex(sec.Name)
		if !ok {
			return errAt(path, sec.HeaderLine, diag.CodeUnknownSection, "unknown tango section: %q", sec.Name)
		}
		if first, dup := firstLine[sec.Name]; dup {
			return errAt(path, sec.HeaderLine, diag.CodeDuplicateSection, "duplicate tango:%s section (first declared at line %d)", sec.Name, first)
		}
		if idx < maxOrder {
			return errAt(path, sec.HeaderLine, diag.CodeSectionOrder, "tango:%s appears out of order", sec.Name)
		}
		firstLine[sec.Name] = sec.HeaderLine
		maxOrder = idx
	}
	return nil
}
