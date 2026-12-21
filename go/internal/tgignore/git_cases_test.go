//ff:func feature=tangdown type=util control=sequence
//ff:what gitCases — the .tgignore contents of the git parity test (one item is one file)
package tgignore

func gitCases() []string {
	return []string{
		// plain names, anchoring, directory-only
		"foo", "foo/", "/foo", "/foo/", "vendor", "foo/bar", "/src/foo", "x/build",
		"build/", "/build/", "bar/foo", "/bar/foo", "bar/foo/", "lib/", "gen/", "a/b/c", "/a/b",
		// globs never cross "/"
		"*.log", "*.GO", "?.txt", "[ab].go", "[!a].go", "[^a].go", "[a-c].go", "[[:digit:]].go",
		"*/x.go", "src/*.go", "a/*/c", "/*.go", "*o/", "b*/", "doc*/", "foo/*", "[]a].go", "x[*]y.go",
		// "**"
		"**/foo", "**/foo/bar", "foo/**", "foo/**/", "src/**", "**", "**/", "docs/**/c.go",
		"a/**/d.go", "deep/**/foo", "a/**/b", "**/*.log", "src/**/*.go", "abc/**/x.go",
		"**/b/**", "**/a/b", "a**b.go", "**/foo/",
		// negation: last match wins, parent exclusion
		"*.log\n!src/a.log", "!src/a.log\n*.log", "src/\n!src/a.log", "src/*\n!src/foo/",
		"*.go\n!/a.go", "foo/\n!foo/x.go", "foo/*\n!foo/x.go", "foo/**\n!foo/x.go",
		"test.go\n!lib/test.go", "*.go\n!*.go", "*.go\n!*.go\n*.go", "**\n!*/\n!*.go",
		"*\n!keep/\n!keep/me.go", "/*\n!/keep\n/keep/*\n!/keep/me.go", "*\n!*/",
		"*.go\n!foo/\n!foo/x.go", "deep/a/\n!deep/a/b/", "!bang.go", "!*.go",
		"*\n!*/\n*/\n!src/", "foo/**/\n!foo/bar/",
		// comments, escapes, trailing spaces
		"#hash.go", "\\#hash.go", "\\!bang.go", "*.go   ", "a\\ b.go", "end\\ ", "end   ",
		"\\*.go", "x\\*y.go", "# comment\n\n*.md",
		// non-ASCII
		"한글/", "*.go\n!한글/파일.go",
		// invalid patterns match nothing
		"[abc", "foo\\",
	}
}
