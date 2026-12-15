//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what checkDuplicateDefNames — reports repeated tango:Definitions terms
package validate

import "github.com/toulminhq/tangocore/go/pkg/ast"

// checkDuplicateDefNames reports every Definitions term name declared more
// than once.
func checkDuplicateDefNames(doc *ast.Document) []error {
	locs := make([]nameLoc, len(doc.Defs))
	for i, d := range doc.Defs {
		locs[i] = nameLoc{Name: d.Name, At: orStmt(d.NameSpan, defAt(d))}
	}
	return checkDuplicates(doc.Path, "", "Definitions term", locs)
}
