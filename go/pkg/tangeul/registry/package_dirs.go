//ff:func feature=tango type=util control=sequence
//ff:what PackageDirs — every directory under a root, the root included, that holds TANGO documents, in walk order
package registry

import (
	"io/fs"
	"path/filepath"
)

// PackageDirs walks root recursively (filepath.WalkDir: lexical order,
// symbolic links not followed) and returns every directory, root included,
// that is a TANGO package — one holding TANGO documents, as a See path is
// judged (isTangoPackageDir). A directory that cannot be read is returned too,
// so its package check reports it (TGV-032); directories without TANGO
// documents are left out. Each path is root joined with the relative path.
func PackageDirs(root string) []string {
	var dirs []string
	_ = filepath.WalkDir(root, func(path string, e fs.DirEntry, err error) error {
		if err != nil || !e.IsDir() {
			return nil
		}
		if ok, _ := isTangoPackageDir(path); ok {
			dirs = append(dirs, path)
		}
		return nil
	})
	return dirs
}
