//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what splitSections — split file lines into tango: section blocks, rejecting malformed section headers
package parser

// splitSections scans lines for `## tango:<Name>` headings and returns one
// section per heading, with content spanning to the next ATX heading or EOF.
// Non-tango content (titles, prose, other headings) is not included in any
// section. A line that looks like a tango header but is not exactly
// `## tango:<Name>` is an error at its line (malformedHeaderErrors).
func splitSections(lines []string, path string) ([]section, error) {
	if err := joinErrors(malformedHeaderErrors(lines, path)); err != nil {
		return nil, err
	}
	var secs []section
	i := 0
	for i < len(lines) {
		sec, next, ok := extractSection(lines, i)
		if ok {
			secs = append(secs, sec)
		}
		i = next
	}
	return secs, nil
}
