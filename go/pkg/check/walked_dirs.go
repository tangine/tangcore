//ff:func feature=check type=command control=sequence
//ff:what walkedDirs — every directory under root, root included, that m does not exclude, not descending into excluded ones
package check

import (
	"io/fs"

	"github.com/tangine/tangast/go/pkg/ignore"
)

// walkedDirs returns every directory (*ignore.Matcher).WalkDir reaches from
// root, root included, in its lexical order: an excluded directory is not
// descended into, so nothing inside it comes back, even what a later "!"
// pattern re-includes — as in git — and symbolic links are not followed. A
// directory that cannot be read is still returned (only its contents are
// missing). Each path is root joined with the relative path.
func walkedDirs(root string, m *ignore.Matcher) []string {
	var dirs []string
	_ = m.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			dirs = append(dirs, path)
		}
		return nil
	})
	return dirs
}
