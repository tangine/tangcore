//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestTrimIgnoreTrailingSpaces — trailing spaces go, a backslash-escaped one stays
package tgignore

import "testing"

func TestTrimIgnoreTrailingSpaces(t *testing.T) {
	cases := map[string]string{
		"foo   ": "foo",
		`foo\ `:  `foo\ `,
		`foo\  `: `foo\ `,
		"  foo":  "  foo",
		"a b ":   "a b",
		"   ":    "",
		`foo\`:   `foo\`,
		`foo\\ `: `foo\\`,
		"":       "",
	}
	for in, want := range cases {
		if got := trimIgnoreTrailingSpaces(in); got != want {
			t.Errorf("trim(%q) = %q, want %q", in, got, want)
		}
	}
}
