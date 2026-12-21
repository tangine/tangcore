//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what FencedLines — mark the lines that belong to fenced code blocks (``` / ~~~), delimiters included
package parser

// FencedLines returns, for each line, whether it belongs to a fenced code
// block — the opening and closing fence lines included; an unclosed fence runs
// to EOF. Markdown treats fence contents as code text, so a `## tangdown:` header
// or list item inside a fence is documentation, not a tangdown section. Codecs
// that rescan the source (codec/en) use the same mask so their section
// boundaries match the parser's.
func FencedLines(lines []string) []bool {
	fenced := make([]bool, len(lines))
	var ch byte
	n := 0
	for i, line := range lines {
		fenced[i], ch, n = fenceStep(line, ch, n)
	}
	return fenced
}
