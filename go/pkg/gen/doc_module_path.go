//ff:func feature=tangdown type=codegen control=sequence
//ff:what docModulePath — the module path of the nearest go.mod above a document, the root its logical See paths resolve under
package gen

import (
	"path/filepath"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// docModulePath returns the module path declared by the nearest go.mod at or
// above doc's directory (findModulePath): the project root a logical See path
// other than tangdown/… and tangstd/… is relative to (resolveSeePath). It is ""
// when doc has no path, its directory does not exist on disk (docDirExists)
// or no go.mod encloses it.
func docModulePath(doc *ast.Document) string {
	if !docDirExists(doc) {
		return ""
	}
	dir, err := filepath.Abs(filepath.Dir(doc.Path))
	if err != nil {
		return ""
	}
	_, module, err := findModulePath(goSourceDir(dir))
	if err != nil {
		return ""
	}
	return module
}
