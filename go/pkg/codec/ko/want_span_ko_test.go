//ff:func feature=tangdown type=parser control=sequence
//ff:what wantSpanKo — test helper: the expected span of sub on a source line, found after the text after
package ko

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// wantSpanKo returns the span of the first sub on line (1-based) of lines
// that follows the first occurrence of after ("" = from the line start), in
// 1-based byte columns, end exclusive — computed from the source alone, so a
// parser span can be checked against it.
func wantSpanKo(t *testing.T, lines []string, line int, after, sub string) ast.Span {
	t.Helper()
	text := lines[line-1]
	from := strings.Index(text, after)
	i := strings.Index(text[from+len(after):], sub)
	if from < 0 || i < 0 {
		t.Fatalf("line %d %q: no %q after %q", line, text, sub, after)
	}
	start := from + len(after) + i + 1
	return ast.Span{Line: line, Col: start, EndLine: line, EndCol: start + len(sub)}
}
