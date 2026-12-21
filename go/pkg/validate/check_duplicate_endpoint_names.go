//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what checkDuplicateEndpointNames — reports repeated tangdown:Provides endpoint names
package validate

import "github.com/tangine/tangcore/go/pkg/ast"

// checkDuplicateEndpointNames reports every `provides` endpoint name
// declared more than once.
func checkDuplicateEndpointNames(doc *ast.Document) []error {
	locs := make([]nameLoc, len(doc.Provides))
	for i, ep := range doc.Provides {
		locs[i] = nameLoc{Name: ep.Name, At: orStmt(ep.NameSpan, endpointAt(ep))}
	}
	return checkDuplicates(doc.Path, "", "Endpoint name", locs)
}
