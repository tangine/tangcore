//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what stripProvides — clear the provides do statements of a document, keeping its judgment part and require-only endpoints
package gen

import "github.com/tangine/tangcore/go/pkg/ast"

// stripProvides clears the do statements of every provides endpoint of doc
// and reports whether there were any. gen refuses a provides body with do
// statements (checkEndpointDos); what is left — rules, cases, Internal and
// require-only endpoints (which render nothing and must not pull in the tangdown
// import) — is what the example compile test still generates and builds.
func stripProvides(doc *ast.Document) bool {
	stripped := false
	for i := range doc.Provides {
		if len(doc.Provides[i].Execs) > 0 {
			stripped = true
		}
		doc.Provides[i].Execs = nil
	}
	return stripped
}
