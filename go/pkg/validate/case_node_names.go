//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what caseNodeNames — every node name of one case in declaration order
package validate

import "github.com/tangine/tangcore/go/pkg/ast"

// caseNodeNames returns every node name registered in c in declaration
// order (the deterministic DFS root order of the per-case cycle checks).
func caseNodeNames(c ast.Case) []string {
	names := make([]string, len(c.Nodes))
	for i, n := range c.Nodes {
		names[i] = n.Name
	}
	return names
}
