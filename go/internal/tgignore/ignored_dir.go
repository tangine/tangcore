//ff:func feature=tangdown type=util control=sequence
//ff:what ignoredDir — whether a directory met in the walk of root is ignored (root itself never is)
package tgignore

import "path/filepath"

// ignoredDir reports whether the directory path, met while walking root, is
// ignored by rules, matched by its slash-separated path relative to root.
// root itself is never ignored.
func ignoredDir(root, path string, rules Rules) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == "." {
		return false
	}
	return rules.Ignored(filepath.ToSlash(rel), true)
}
