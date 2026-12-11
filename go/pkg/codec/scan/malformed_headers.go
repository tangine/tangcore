//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what MalformedHeaders — list the unfenced lines that look like a tango header but are malformed
package scan

// MalformedHeaders returns every line outside fenced code blocks that is meant
// as a tango section header but is not the exact `## tango:<Name>` form (see
// malformedHeader). The codec reports each one at its line number instead of
// silently treating it as documentation.
func MalformedHeaders(lines []Line) []Line {
	fenced := fenceMask(lines)
	var bad []Line
	for i, ln := range lines {
		if !fenced[i] && malformedHeader(ln.Text) {
			bad = append(bad, ln)
		}
	}
	return bad
}
