//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestGlobToRegexp — escapes, sets, POSIX classes, multibyte runes
package tgignore

import "testing"

func TestGlobToRegexp(t *testing.T) {
	cases := []struct {
		glob, name string
		want       bool
	}{
		{`\*.go`, "*.go", true},
		{`\*.go`, "a.go", false},
		{`\#x`, "#x", true},
		{`a.go`, "abgo", false},
		{`[a\]]`, "]", true},
		{`[\`, "x", false},
		{`[[:alpha:]]`, "q", true},
		{`[[:x]`, "[", true},
		{`[[a]`, "[", true},
		{`?`, "한", true},
		{`한*`, "한글", true},
		{`[!]]`, "a", true},
	}
	for _, c := range cases {
		re, err := globToRegexp(c.glob)
		got := err == nil && re.MatchString(c.name)
		if got != c.want {
			t.Errorf("glob %q vs %q: got %v (err %v), want %v", c.glob, c.name, got, err, c.want)
		}
	}
}
