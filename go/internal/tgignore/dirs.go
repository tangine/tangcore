//ff:func feature=tangdown type=util control=sequence
//ff:what Dirs — every directory under root, root included, that rules do not ignore, not descending into ignored ones
package tgignore

import (
	"io/fs"
	"path/filepath"
)

// Dirs walks root (filepath.WalkDir: lexical order, symbolic links not
// followed) and returns every directory, root included, that rules do not
// ignore, matched by its slash-separated path relative to root. An ignored
// directory is not descended into, so nothing inside it comes back, even what
// a later "!" pattern re-includes — as in git. A directory that cannot be
// read is still returned (only its contents are missing). Each path is root
// joined with the relative path.
func Dirs(root string, rules Rules) []string {
	var dirs []string
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if d == nil || !d.IsDir() || err != nil {
			return nil
		}
		if ignoredDir(root, path, rules) {
			return filepath.SkipDir
		}
		dirs = append(dirs, path)
		return nil
	})
	return dirs
}
