//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what findSee — looks up a document's tangdown:See entry by alias
package registry

import "github.com/tangine/tangcore/go/pkg/ast"

// findSee looks up the tangdown:See entry declaring alias in d, if any.
func findSee(d *ast.Document, alias string) (ast.See, bool) {
	for _, s := range d.Sees {
		if s.Alias == alias {
			return s, true
		}
	}
	return ast.See{}, false
}
