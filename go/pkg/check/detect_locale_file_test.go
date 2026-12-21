//ff:func feature=check type=test control=iteration dimension=1
//ff:what TestDetectLocaleFile — detectLocaleFile locates errors with the given path and line, and skips fenced lines
package check

import (
	"strings"
	"testing"
)

func TestDetectLocaleFile(t *testing.T) {
	cases := []struct{ src, want, wantErr string }{
		{"```\n## tangdown:주제\n```\n## tangdown:Rules\n", "en", ""},
		{"\uFEFFa\n## tangdown :Rules\n", "", "doc.md:2: malformed tangdown section header"},
		{"prose\n", "", "doc.md: cannot determine locale"},
	}
	for _, c := range cases {
		got, err := detectLocaleFile("doc.md", []byte(c.src))
		if c.wantErr != "" && (err == nil || !strings.HasPrefix(err.Error(), c.wantErr)) {
			t.Errorf("%q: err = %v, want prefix %q", c.src, err, c.wantErr)
		}
		if c.wantErr == "" && (err != nil || got != c.want) {
			t.Errorf("%q: got %q, %v; want %q", c.src, got, err, c.want)
		}
	}
}
