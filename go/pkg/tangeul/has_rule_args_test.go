//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what hasRuleArgs — test-only: whether any tangdown:Rules entry of a document carries `{…}` rule arguments
package tangeul

import "github.com/tangine/tangcore/go/pkg/ast"

// hasRuleArgs reports whether a tangdown:Rules entry of a carries `{…}` rule
// arguments, which the .geul stream cannot encode.
func hasRuleArgs(a *ast.Document) bool {
	for _, r := range a.Rules {
		if len(r.Args) > 0 {
			return true
		}
	}
	return false
}
