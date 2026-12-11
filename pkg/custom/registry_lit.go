//ff:func feature=custom type=parser control=sequence
//ff:what registryLit — Funcs 초기값이 <toulmin>.Registry{…} 복합 리터럴이면 그 리터럴(초기값 없음·호출·다른 타입은 아님)
package custom

import "go/ast"

// registryLit returns the initializer v of Funcs as a composite literal
// when it is one whose type is the toulmin Registry under the name q
// gives toulmin in its file. A missing initializer (nil), a call, a
// variable or another literal type is not.
func registryLit(v ast.Expr, q qualifiers) (*ast.CompositeLit, bool) {
	lit, ok := v.(*ast.CompositeLit)
	if !ok || typeKey(lit.Type, q) != "toulmin.Registry" {
		return nil, false
	}
	return lit, true
}
