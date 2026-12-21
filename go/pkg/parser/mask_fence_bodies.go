//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what maskFenceBodies — blank out fenced code block contents, keeping the fence delimiter lines
package parser

// maskFenceBodies returns a copy of lines in which every line inside a fenced
// code block, except the fence delimiter lines themselves, is replaced by "".
// Section detection then never sees a header or heading inside a fence, while
// a fence that sits inside a tangdown section still leaves its delimiter lines
// behind to be reported as unreadable.
func maskFenceBodies(lines []string) []string {
	fenced := FencedLines(lines)
	out := make([]string, len(lines))
	for i, line := range lines {
		_, _, _, delim := fenceRun(line)
		if fenced[i] && !delim {
			continue
		}
		out[i] = line
	}
	return out
}
