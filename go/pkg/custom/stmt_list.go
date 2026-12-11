//ff:func feature=custom type=util control=selection
//ff:what stmtList — 노드가 문장 목록을 가지면(블록, switch·select의 절) 그 목록
package custom

import "go/ast"

// stmtList returns the statements n holds in order when it is a block or
// a clause of a switch or select, and nil otherwise.
func stmtList(n ast.Node) []ast.Stmt {
	switch n := n.(type) {
	case *ast.BlockStmt:
		return n.List
	case *ast.CaseClause:
		return n.Body
	case *ast.CommClause:
		return n.Body
	}
	return nil
}
