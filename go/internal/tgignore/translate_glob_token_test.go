//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestTranslateGlobToken — *, ?, classes, escapes (trailing and not) and literal runes
package tgignore

import "testing"

// TestTranslateGlobToken covers every branch of translateGlobToken.
func TestTranslateGlobToken(t *testing.T) {
	cases := []struct {
		glob, want string
		n          int
		ok         bool
	}{
		{"*", "[^/]*", 1, true},
		{"?", "[^/]", 1, true},
		{"[a]", "[a]", 3, true},
		{`\`, "", 0, false},
		{`\*`, `\*`, 2, true},
		{".", `\.`, 1, true},
	}
	for _, c := range cases {
		got, n, err := translateGlobToken(c.glob, 0)
		if got != c.want || n != c.n || (err == nil) != c.ok {
			t.Errorf("translateGlobToken(%q) = %q, %d, %v; want %q, %d, ok=%v", c.glob, got, n, err, c.want, c.n, c.ok)
		}
	}
}
