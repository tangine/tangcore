//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what caseNodeLineIndex — maps each node name in one case to its declared name span
package validate

import "github.com/tangine/tangcore/go/pkg/ast"

// caseNodeLineIndex maps every node name registered in c to the span of its
// declared name (its statement when the name has none).
func caseNodeLineIndex(c ast.Case) map[string]ast.Span {
	idx := make(map[string]ast.Span, len(c.Nodes))
	for _, n := range c.Nodes {
		idx[n.Name] = orStmt(n.NameSpan, nodeAt(n))
	}
	return idx
}
