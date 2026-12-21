//ff:func feature=tangdown type=util control=sequence
//ff:what TestIgnoredDir — root itself is never ignored, a path outside root is not, and anchoring is relative to root
package tgignore

import (
	"path/filepath"
	"testing"
)

// TestIgnoredDir checks ignoredDir: "*" never ignores root itself, a path
// that cannot be made relative to root is not ignored, and "/src" is
// anchored at root (root/src, not root/a/src).
func TestIgnoredDir(t *testing.T) {
	root := filepath.Join("some", "root")
	all := Compile([]string{"*"})
	if ignoredDir(root, root, all) {
		t.Error("root itself must never be ignored")
	}
	if ignoredDir("/abs", "rel", all) {
		t.Error("a path not relative to root must not be ignored")
	}
	anchored := Compile([]string{"/src"})
	if !ignoredDir(root, filepath.Join(root, "src"), anchored) {
		t.Error("/src should be anchored at the walk root")
	}
	if ignoredDir(root, filepath.Join(root, "a", "src"), anchored) {
		t.Error("/src must not match a/src")
	}
}
