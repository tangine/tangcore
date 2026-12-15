//ff:func feature=tango type=util control=iteration dimension=1
//ff:what TangoImports — the Go import paths of the See aliases of a document that name TANGO packages, for gen
package registry

import (
	"fmt"
	"path/filepath"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TangoImports resolves the See references of doc (its Path locates it)
// and returns, keyed by alias, the Go import path of every one whose path
// names a TANGO package (a directory of TANGO documents relative to doc's
// directory; such a local package wins over a Go package of the same path):
// the module path of the nearest go.mod at or above that directory joined
// with the directory below the module root (goImportPath). A See naming a Go
// package is left out — gen resolves its logical path to a Go import path
// (tango/…, tangostd/…, else under the document's module). This is what
// gen.GenerateOptions.Imports takes. The error is a referenced directory that
// cannot be read or has no enclosing Go module.
func TangoImports(doc *ast.Document) (map[string]string, error) {
	dir, err := filepath.Abs(filepath.Dir(doc.Path))
	if err != nil {
		return nil, err
	}
	imports := make(map[string]string)
	for _, s := range doc.Sees {
		target := filepath.Join(dir, s.Package)
		isTango, err := isTangoPackageDir(target)
		if !isTango {
			continue
		}
		path := ""
		if err == nil {
			path, err = goImportPath(target)
		}
		if err != nil {
			return nil, fmt.Errorf("registry: %s: see %q: %w", doc.Path, s.Alias, err)
		}
		imports[s.Alias] = path
	}
	return imports, nil
}
