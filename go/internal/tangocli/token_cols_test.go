//ff:func feature=cli type=command control=iteration dimension=1
//ff:what tokenCols — the byte columns (1-based start, exclusive end) of the nth occurrence of a token in one line of a source
package tangocli

import (
	"strings"
	"testing"
)

// tokenCols returns the 1-based byte column where the nth (0-based)
// occurrence of tok starts in line line (1-based) of src, and the column just
// past it — what a diagnostic about tok must carry as Pos.Col and End.Col.
func tokenCols(t *testing.T, src string, line int, tok string, nth int) (col, end int) {
	t.Helper()
	lines := strings.Split(src, "\n")
	if line < 1 || line > len(lines) {
		t.Fatalf("line %d out of range", line)
	}
	text, off := lines[line-1], 0
	for i := 0; i <= nth; i++ {
		j := strings.Index(text[off:], tok)
		if j < 0 {
			t.Fatalf("token %q #%d not in line %d %q", tok, nth, line, text)
		}
		col, off = off+j+1, off+j+len(tok)
	}
	return col, col + len(tok)
}
