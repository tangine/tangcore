//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what expectIgnored — runs a (patterns, path, is-dir, want) table through ignoredBy
package tgignore

import "testing"

func expectIgnored(t *testing.T, cases []ignoreCase) {
	t.Helper()
	for _, c := range cases {
		if got := ignoredBy(c.lines, c.rel, c.isDir); got != c.want {
			t.Errorf("patterns %q, path %q (dir=%v): got %v, want %v", c.lines, c.rel, c.isDir, got, c.want)
		}
	}
}
