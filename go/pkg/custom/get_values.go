//ff:func feature=custom type=util control=sequence
//ff:what getValues — 본문에서 Context·Backing 매개변수의 Get 결과를 받은 변수 이름(v, ok := ctx.Get("k")의 v)
package custom

import "go/ast"

// getValues returns the names of the variables body assigns the value of
// <p>.Get(...) to, p one of params: the first name of v, ok := p.Get(k),
// of the same with = and of var v, ok = p.Get(k). A blank name is left
// out.
func getValues(body *ast.BlockStmt, params map[string]bool) map[string]bool {
	vals := map[string]bool{}
	if len(params) == 0 {
		return vals
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			addGetValue(vals, params, n.Lhs, n.Rhs)
		case *ast.ValueSpec:
			addGetValue(vals, params, identExprs(n.Names), n.Values)
		}
		return true
	})
	return vals
}
