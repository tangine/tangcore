//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what sectionEnd — find the index of the next unfenced heading line or EOF from start
package scan

// sectionEnd scans lines forward from start and returns the index of the next
// ATX heading line (any level) that is not inside a fenced code block, or
// len(lines) if none remains. fenced is the fenceMask of lines.
func sectionEnd(lines []Line, fenced []bool, start int) int {
	i := start
	for i < len(lines) && (fenced[i] || !isHeading(lines[i].Text)) {
		i++
	}
	return i
}
