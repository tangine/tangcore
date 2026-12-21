//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what Detect judgments that need the evidence and severity of individual counters
package gen

import "github.com/tangine/tangcore/go/pkg/ast"

func caseHasLevel(c ast.Case) bool {
	for _, node := range c.Nodes {
		if node.Level != ast.LevelUnset {
			return true
		}
	}
	return false
}
