//ff:func feature=tangdown type=parser control=sequence
//ff:what tokenSpan — test helper: the span of tok where it first follows before on one line of a source
package parser

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// tokenSpan returns the span of tok in line (1-based) of src, at the first
// place where it follows before: byte columns, 1-based, end exclusive. It
// fails t when the text is not on that line.
func tokenSpan(t *testing.T, src string, line int, before, tok string) ast.Span {
	t.Helper()
	text := strings.Split(src, "\n")[line-1]
	i := strings.Index(text, before+tok)
	if i < 0 {
		t.Fatalf("line %d %q has no %q", line, text, before+tok)
	}
	col := i + len(before) + 1
	return ast.Span{Line: line, Col: col, EndLine: line, EndCol: col + len(tok)}
}
