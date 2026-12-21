//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what judgmentOnly — test-only: a copy of a document with every provides do statement removed
package tangeul

import "github.com/tangine/tangcore/go/pkg/ast"

// judgmentOnly returns a shallow copy of a whose provides endpoints carry no do
// statements (Execs nil); a itself is not modified. A provides do statement has
// no GEUL TOULMIN slot, so the golden .geul streams hold the judgment-only form
// of their .md fixtures, and the parity tests compare against this form.
func judgmentOnly(a *ast.Document) *ast.Document {
	c := *a
	c.Provides = make([]ast.Endpoint, len(a.Provides))
	for i, ep := range a.Provides {
		ep.Execs = nil
		c.Provides[i] = ep
	}
	return &c
}
