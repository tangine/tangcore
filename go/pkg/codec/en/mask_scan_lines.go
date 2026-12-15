//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what maskScanLines — drop a leading BOM and blank fenced-code lines so the scanner's sections match the parser's
package en

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/parser"
)

// maskScanLines returns a copy of lines whose Text is "" on every line that
// parser.FencedLines marks as fenced code, keeping each Span. A `## tango:`
// header or list item inside a fence is code text in Markdown, so the parser
// never opens a section there; blanking those lines before scan.ScanSections
// keeps the anchor walk on the same section boundaries. Spans are untouched,
// so the residual prose sweep still tiles every byte. A UTF-8 BOM is likewise
// dropped from the first line's Text (the parser ignores it), so a header on
// line 1 is still recognized.
func maskScanLines(lines []scan.Line) []scan.Line {
	texts := make([]string, len(lines))
	for i, ln := range lines {
		texts[i] = ln.Text
	}
	fenced := parser.FencedLines(texts)
	out := append([]scan.Line(nil), lines...)
	for i := range out {
		if fenced[i] {
			out[i].Text = ""
		}
	}
	if len(out) > 0 {
		out[0].Text = strings.TrimPrefix(out[0].Text, "\uFEFF")
	}
	return out
}
