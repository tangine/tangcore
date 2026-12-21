//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what fenceMask — mark the lines that open, close, or sit inside a fenced code block
package scan

// fenceMask marks every line that belongs to a fenced code block (``` or ~~~):
// the opening fence, its content, and the closing fence. A fence closes on a
// line of at least as many of the same fence character and nothing else; an
// unclosed fence runs to EOF. Fenced lines are never section headers and never
// end a section, so a `## tangdown:` example inside a code block is documentation.
func fenceMask(lines []Line) []bool {
	mask := make([]bool, len(lines))
	var fence string
	for i, ln := range lines {
		if fence == "" {
			fence = fenceOpen(ln.Text)
			mask[i] = fence != ""
			continue
		}
		mask[i] = true
		if fenceCloses(ln.Text, fence) {
			fence = ""
		}
	}
	return mask
}
