//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what checkDuplicateSeeAlias — reports repeated tangdown:See aliases
package validate

import "github.com/tangine/tangcore/go/pkg/ast"

// checkDuplicateSeeAlias reports every `see` alias declared more than once.
func checkDuplicateSeeAlias(doc *ast.Document) []error {
	locs := make([]nameLoc, len(doc.Sees))
	for i, s := range doc.Sees {
		locs[i] = nameLoc{Name: s.Alias, At: orStmt(s.AliasSpan, seeAt(s))}
	}
	return checkDuplicates(doc.Path, "", "See alias", locs)
}
