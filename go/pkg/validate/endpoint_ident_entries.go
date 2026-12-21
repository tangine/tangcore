//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what endpointIdentEntries — the exported function identifiers gen emits for Provides endpoints
package validate

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// endpointIdentEntries lists the exported function identifier gen emits for
// every usable tangdown:Provides endpoint.
func endpointIdentEntries(doc *ast.Document) []goIdentEntry {
	var out []goIdentEntry
	for _, ep := range doc.Provides {
		if isNameless(ep.Name) {
			continue
		}
		out = append(out, goIdentEntry{Ident: goIdentExported(ep.Name), Owner: fmt.Sprintf("endpoint %q", ep.Name), At: orStmt(ep.NameSpan, endpointAt(ep))})
	}
	return out
}
