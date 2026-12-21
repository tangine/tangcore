//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestTranslatePosixClass — a [ that opens no POSIX class is literal; [:name:] is kept whole
package tgignore

import "testing"

// TestTranslatePosixClass covers every branch of translatePosixClass.
func TestTranslatePosixClass(t *testing.T) {
	cases := []struct {
		glob, want string
		n          int
	}{
		{"[a", `\[`, 1},
		{"[:alpha", `\[`, 1},
		{"[:digit:]x", "[:digit:]", 9},
	}
	for _, c := range cases {
		if got, n := translatePosixClass(c.glob, 0); got != c.want || n != c.n {
			t.Errorf("translatePosixClass(%q) = %q, %d; want %q, %d", c.glob, got, n, c.want, c.n)
		}
	}
}
