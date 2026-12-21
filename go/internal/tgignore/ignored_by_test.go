//ff:func feature=tangdown type=util control=sequence
//ff:what ignoredBy — compiles pattern lines and judges one relative path
package tgignore

func ignoredBy(lines []string, rel string, isDir bool) bool {
	return Compile(lines).Ignored(rel, isDir)
}
