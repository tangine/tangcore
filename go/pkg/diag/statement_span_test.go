//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestStatementSpan — the span skips indentation and a list marker and ends after the last non-blank byte; a blank line has none
package diag

import "testing"

func TestStatementSpan(t *testing.T) {
	cases := []struct {
		line       string
		start, end int
	}{
		{"", 0, 0},
		{"   \t", 0, 0},
		{"## tangdown:Cases", 1, 18},
		{"  - `x` is a general rule  ", 5, 26},
		{"\t3. do `f`", 5, 11},
	}
	for _, c := range cases {
		s, e := statementSpan(c.line)
		if s != c.start || e != c.end {
			t.Errorf("statementSpan(%q) = %d, %d; want %d, %d", c.line, s, e, c.start, c.end)
		}
	}
}
