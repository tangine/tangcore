//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestTranslateGlobClass — negation, a leading ], items and the unterminated class
package tgignore

import "testing"

// TestTranslateGlobClass covers every branch of translateGlobClass.
func TestTranslateGlobClass(t *testing.T) {
	cases := []struct {
		glob, want string
		n          int
		ok         bool
	}{
		{"[ab]", "[ab]", 4, true},
		{"[!a]", "[^a]", 4, true},
		{"[^a]", "[^a]", 4, true},
		{"[]a]", `[\]a]`, 4, true},
		{"[", "", 0, false},
		{"[ab", "", 0, false},
	}
	for _, c := range cases {
		got, n, err := translateGlobClass(c.glob, 0)
		if got != c.want || n != c.n || (err == nil) != c.ok {
			t.Errorf("translateGlobClass(%q) = %q, %d, %v; want %q, %d, ok=%v", c.glob, got, n, err, c.want, c.n, c.ok)
		}
	}
}
