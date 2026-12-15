//ff:func feature=tango type=codegen control=iteration dimension=1
//ff:what findSee — looks up a tango:See entry by alias
package gen

import "github.com/toulminhq/tangocore/go/pkg/ast"

// findSee looks up the tango:See entry declaring alias, if any.
func findSee(doc *ast.Document, alias string) (ast.See, bool) {
	for _, s := range doc.Sees {
		if s.Alias == alias {
			return s, true
		}
	}
	return ast.See{}, false
}
