//ff:func feature=tango type=util control=sequence
//ff:what docDirExists — whether a document has a path whose directory exists on disk, the place its Go packages are located from
package gen

import (
	"os"
	"path/filepath"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// docDirExists reports whether doc has a path whose directory is a directory
// on disk. The Funcs check locates every referenced Go package from there
// (the module of that directory); a document without a path, or placed at a
// path whose directory does not exist (a program-built AST, or one given a
// virtual place), has no module to locate them from.
func docDirExists(doc *ast.Document) bool {
	if doc.Path == "" {
		return false
	}
	info, err := os.Stat(filepath.Dir(doc.Path))
	return err == nil && info.IsDir()
}
