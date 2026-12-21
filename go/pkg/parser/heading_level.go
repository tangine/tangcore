//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what headingLevel — report the CommonMark ATX heading level of a line (0 when not a heading)
package parser

// headingLevel returns the level (1-6) of line when it is a CommonMark ATX
// heading — at most three leading spaces, one to six '#', then a space, a tab,
// or end of line — and 0 otherwise. "#2 note" or "####### x" are text, not
// headings, so they never close a tangdown section.
func headingLevel(line string) int {
	i := 0
	for i < len(line) && line[i] == ' ' {
		i++
	}
	if i > 3 {
		return 0
	}
	n := 0
	for i+n < len(line) && line[i+n] == '#' {
		n++
	}
	if n == 0 || n > 6 {
		return 0
	}
	if i+n < len(line) && line[i+n] != ' ' && line[i+n] != '\t' {
		return 0
	}
	return n
}
