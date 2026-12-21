//ff:type feature=tangdown type=model
//ff:what ignoreCase — one row of an ignore table (pattern lines, relative path, is-dir, want)
package tgignore

type ignoreCase struct {
	lines []string
	rel   string
	isDir bool
	want  bool
}
