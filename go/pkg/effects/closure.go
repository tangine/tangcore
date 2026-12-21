//ff:func feature=tangdown type=analyzer control=sequence
//ff:what Closure — static effect summary of one endpoint: its body's do statements in source order
package effects

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// Closure computes the static effect summary of endpoint: the do statements
// of its tangdown:Provides body, in source order (execEntries). Cases only
// judge, so nothing else is reached; an endpoint without do statements yields
// an empty, non-nil slice. An endpoint name unknown in doc is an error.
func Closure(doc *ast.Document, endpoint string) ([]Entry, error) {
	ep := findEndpoint(doc, endpoint)
	if ep == nil {
		return nil, fmt.Errorf("tangdown: unknown endpoint %q", endpoint)
	}
	return execEntries(fmt.Sprintf("provides %q", ep.Name), ep.Execs), nil
}
