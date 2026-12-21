//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what findSee — looks up a tangdown:See entry by alias
package gen

import "github.com/tangine/tangcore/go/pkg/ast"

// findSee looks up the tangdown:See entry declaring alias, if any.
func findSee(doc *ast.Document, alias string) (ast.See, bool) {
	for _, s := range doc.Sees {
		if s.Alias == alias {
			return s, true
		}
	}
	return ast.See{}, false
}
