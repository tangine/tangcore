//ff:func feature=custom type=util control=selection
//ff:what typeKey — 타입 식 하나를 비교용 열쇠로: 이름은 그대로, 빈 interface{}는 any, 패키지 한정 타입은 selectorKey, 그 밖은 ?
package custom

import "go/ast"

// typeKey is the key shapes compares for one type expression, from the
// AST alone: an identifier is its name (bool, any, error), an empty
// interface{} is any, a qualified type goes through selectorKey, and any
// other expression (pointer, slice, variadic, ...) is "?", which no
// shape holds.
func typeKey(e ast.Expr, q qualifiers) string {
	switch t := e.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.InterfaceType:
		if len(t.Methods.List) == 0 {
			return "any"
		}
	case *ast.SelectorExpr:
		return selectorKey(t, q)
	}
	return "?"
}
