//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestTranslateGlobClassItem — escapes (trailing and not), POSIX classes and plain runes
package tgignore

import "testing"

// TestTranslateGlobClassItem covers every branch of translateGlobClassItem.
func TestTranslateGlobClassItem(t *testing.T) {
	cases := []struct {
		glob, want string
		n          int
	}{
		{`\`, `\\`, 1},
		{`\.`, `\.`, 2},
		{"[:alpha:]", "[:alpha:]", 9},
		{"가", "가", 3},
	}
	for _, c := range cases {
		if got, n := translateGlobClassItem(c.glob, 0); got != c.want || n != c.n {
			t.Errorf("translateGlobClassItem(%q) = %q, %d; want %q, %d", c.glob, got, n, c.want, c.n)
		}
	}
}
