//ff:func feature=tango type=util control=iteration dimension=1
//ff:what importNames — a superset of the file-scope names gen's import block binds for doc
package validate

import (
	"sort"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// importNames returns a sorted superset of gen.ImportNames(doc): the fixed
// imports (fixedImportNames) and every See alias's import name (importName).
func importNames(doc *ast.Document) []string {
	names := fixedImportNames(doc)
	for _, s := range doc.Sees {
		names = append(names, importName(s.Alias))
	}
	sort.Strings(names)
	return names
}
