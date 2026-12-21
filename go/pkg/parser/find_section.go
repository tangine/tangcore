//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what findSection — look up a section by name
package parser

// findSection returns the section named name and true, or ok=false when the
// document has no such section.
func findSection(secs []section, name string) (section, bool) {
	for _, sec := range secs {
		if sec.Name == name {
			return sec, true
		}
	}
	return section{}, false
}
