//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what ScanSections — split lines into `## tangdown:` sections, closing scope on any unfenced heading
package scan

// ScanSections walks lines and returns each `## tangdown:<Name>` section along with
// the preamble lines before the first such section. An ATX heading of any level
// closes a section's scope; lines inside fenced code blocks are neither headers
// nor section ends. Lines outside sections also arise between and after
// sections; the consumer fills that residual prose by sweeping the full line
// table. Section.Name is verbatim.
func ScanSections(lines []Line) (preamble []Line, secs []Section) {
	fenced := fenceMask(lines)
	i := 0
	for i < len(lines) {
		name, ok := sectionName(lines[i].Text)
		ok = ok && !fenced[i]
		if !ok && len(secs) == 0 {
			preamble = append(preamble, lines[i])
		}
		if !ok {
			i++
			continue
		}
		var sec Section
		sec, i = newSection(lines, fenced, i, name)
		secs = append(secs, sec)
	}
	return preamble, secs
}
