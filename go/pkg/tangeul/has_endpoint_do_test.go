//ff:func feature=tango type=util control=iteration dimension=1
//ff:what hasEndpointDo — test-only: whether any provides endpoint of a document holds a do statement
package tangeul

import "github.com/toulminhq/tangocore/go/pkg/ast"

// hasEndpointDo reports whether a provides endpoint of a carries a do statement,
// which the .geul stream cannot encode.
func hasEndpointDo(a *ast.Document) bool {
	for _, ep := range a.Provides {
		if len(ep.Execs) > 0 {
			return true
		}
	}
	return false
}
