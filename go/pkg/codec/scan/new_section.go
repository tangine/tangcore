//ff:func feature=tangdown type=parser control=sequence
//ff:what newSection — build the Section headed at lines[i] and return the index after it
package scan

// newSection builds the `## tangdown:<name>` Section whose header is lines[i]: its
// content runs to the next unfenced heading (sectionEnd). It returns the
// section and the index to resume scanning from.
func newSection(lines []Line, fenced []bool, i int, name string) (Section, int) {
	end := sectionEnd(lines, fenced, i+1)
	return Section{
		Name:       name,
		HeaderSpan: lines[i].Span,
		HeaderNo:   lines[i].No,
		Lines:      lines[i+1 : end],
	}, end
}
