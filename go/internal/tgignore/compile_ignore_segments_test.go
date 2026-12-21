//ff:func feature=tangdown type=parser control=sequence
//ff:what TestCompileIgnoreSegments — ** becomes a nil segment, globs compile, a bad glob fails
package tgignore

import "testing"

// TestCompileIgnoreSegments covers every branch of compileIgnoreSegments.
func TestCompileIgnoreSegments(t *testing.T) {
	segs, ok := compileIgnoreSegments([]string{"a", "**", "*.md"})
	if !ok || len(segs) != 3 || segs[1] != nil || !segs[0].MatchString("a") || !segs[2].MatchString("x.md") {
		t.Errorf("compileIgnoreSegments = %v, %v", segs, ok)
	}
	if segs, ok := compileIgnoreSegments([]string{"a", "[x"}); ok || segs != nil {
		t.Errorf("unterminated class = %v, %v; want nil, false", segs, ok)
	}
}
