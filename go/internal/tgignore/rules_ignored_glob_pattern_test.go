//ff:func feature=tangdown type=util control=sequence
//ff:what TestRulesIgnored_GlobPattern — *, ?, [...] and [!...] never cross a /
package tgignore

import "testing"

func TestRulesIgnored_GlobPattern(t *testing.T) {
	expectIgnored(t, []ignoreCase{
		{[]string{"*.json"}, "config.json", false, true},
		{[]string{"*.json"}, "a/b/config.json", false, true},
		{[]string{"*.json"}, "main.go", false, false},
		{[]string{"?.txt"}, "b.txt", false, true},
		{[]string{"?.txt"}, "ab.txt", false, false},
		{[]string{"[ab].go"}, "a.go", false, true},
		{[]string{"[ab].go"}, "c.go", false, false},
		{[]string{"[!a].go"}, "a.go", false, false},
		{[]string{"[!a].go"}, "c.go", false, true},
		{[]string{"[^a].go"}, "c.go", false, true},
		{[]string{"[a-c].go"}, "b.go", false, true},
		{[]string{"[]x].go"}, "].go", false, true},
		{[]string{"[[:digit:]].go"}, "7.go", false, true},
		{[]string{"[[:digit:]].go"}, "x.go", false, false},
		{[]string{"src/*.go"}, "src/a.go", false, true},
		{[]string{"src/*.go"}, "src/sub/a.go", false, false},
		{[]string{"a/*/c"}, "a/b/c", false, true},
		{[]string{"a/*/c"}, "a/b/x/c", false, false},
		{[]string{"/*.go"}, "a.go", false, true},
		{[]string{"/*.go"}, "foo/a.go", false, false},
	})
}
