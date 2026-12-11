//ff:func feature=custom type=util control=iteration dimension=1
//ff:what stmtNodes — 문장 목록을 노드 목록으로(usesName에 넘기려고)
package custom

import "go/ast"

// stmtNodes returns stmts as nodes, for usesName.
func stmtNodes(stmts []ast.Stmt) []ast.Node {
	out := make([]ast.Node, 0, len(stmts))
	for _, s := range stmts {
		out = append(out, s)
	}
	return out
}
