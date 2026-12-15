//ff:func feature=tango type=util control=iteration dimension=1
//ff:what hasRuleArgs — test-only: whether any tango:Rules entry of a document carries `{…}` rule arguments
package tangeul

import "github.com/toulminhq/tangocore/go/pkg/ast"

// hasRuleArgs reports whether a tango:Rules entry of a carries `{…}` rule
// arguments, which the .geul stream cannot encode.
func hasRuleArgs(a *ast.Document) bool {
	for _, r := range a.Rules {
		if len(r.Args) > 0 {
			return true
		}
	}
	return false
}
