//ff:func feature=custom type=util control=sequence
//ff:what indexGuards — 함수에서 비어 있지 않음을 보이는 것(len(x), range x, x == "" 비교, 맵·고정 배열 매개변수)의 열쇠(exprKey)
package custom

import "go/ast"

// indexGuards returns the keys (exprKey) of the expressions d shows are
// checked for emptiness or cannot be short (TSV-018): the argument of a
// len call, the operand of a range, a side of an == or != comparison with
// "", and the parameters of map or fixed-size array type.
func indexGuards(d *ast.FuncDecl) map[string]bool {
	guards := fixedParams(d)
	ast.Inspect(d.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			guards[lenArg(n)] = true
		case *ast.RangeStmt:
			guards[exprKey(n.X)] = true
		case *ast.BinaryExpr:
			guards[emptyStringSide(n)] = true
		}
		return true
	})
	delete(guards, "")
	return guards
}
