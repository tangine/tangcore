//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestSourceMarker — numbered, dash, and non-marker lines, and an offset past the source
package doc

import "testing"

// TestSourceMarker checks that sourceMarker returns the authored `N. ` marker
// (after spaces or tabs) and falls back to `- ` for a dash item, digits without
// `. `, digits at the end of the source, an empty number, and an offset past
// the source.
func TestSourceMarker(t *testing.T) {
	cases := []struct {
		src  string
		off  uint32
		want string
	}{
		{"  1. `a`\n", 0, "1. "},
		{"\t10. `a`\n", 0, "10. "},
		{"x\n  7. do\n", 2, "7. "},
		{"  - `a`\n", 0, "- "},
		{"  12) `a`\n", 0, "- "},
		{"  12.x\n", 0, "- "},
		{"  12.", 0, "- "},
		{"  . `a`\n", 0, "- "},
		{"  1. `a`\n", 99, "- "},
	}
	for _, tc := range cases {
		if got := sourceMarker([]byte(tc.src), tc.off); got != tc.want {
			t.Errorf("sourceMarker(%q, %d) = %q, want %q", tc.src, tc.off, got, tc.want)
		}
	}
}
