//ff:func feature=tango type=util control=iteration dimension=1
//ff:what caseNames — every case name of doc in declaration order
package validate

import "github.com/toulminhq/tangocore/go/pkg/ast"

// caseNames returns every case name of doc in declaration order (the
// deterministic DFS root order of the case-level cycle checks).
func caseNames(doc *ast.Document) []string {
	names := make([]string, len(doc.Cases))
	for i, c := range doc.Cases {
		names[i] = c.Name
	}
	return names
}
