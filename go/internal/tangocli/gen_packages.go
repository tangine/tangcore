//ff:func feature=cli type=command control=sequence
//ff:what genPackages — translatego-translates the TANGO packages of a directory or of a .md file's directory and writes them under out
package tangocli

import (
	"fmt"
	"path/filepath"

	"github.com/toulminhq/tangocore/go/pkg/translatego"
)

// genPackages generates the input of tango gen package by package with
// translatego.Translate: a directory gives every package under it (packageDirs), a
// .md file the package of its directory. The files are written under out at
// their place relative to the input root (writeGenFiles). An empty out is an
// error — a package is several files, so it has no stdout form.
func genPackages(path string, isDir bool, out string) error {
	if out == "" {
		return fmt.Errorf("-o/--out is required for %s: give the output folder", path)
	}
	root, dirs := filepath.Dir(path), []string{filepath.Dir(path)}
	if isDir {
		root, dirs = path, packageDirs(path)
	}
	files, _, err := translatego.Translate(dirs, translatego.Options{Loaders: defaultLoaders()})
	if err != nil {
		return err
	}
	return writeGenFiles(root, out, files)
}
