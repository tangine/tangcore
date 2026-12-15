//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what checkDuplicateCaseNames — reports repeated `in case of` names
package validate

import "github.com/toulminhq/tangocore/go/pkg/ast"

// checkDuplicateCaseNames reports every case name declared more than once
// across the document.
func checkDuplicateCaseNames(doc *ast.Document) []error {
	locs := make([]nameLoc, len(doc.Cases))
	for i, c := range doc.Cases {
		locs[i] = nameLoc{Name: c.Name, At: orStmt(c.NameSpan, caseAt(c))}
	}
	return checkDuplicates(doc.Path, "", "case name", locs)
}
