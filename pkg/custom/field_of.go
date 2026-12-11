//ff:func feature=custom type=util control=sequence
//ff:what fieldOf — 복합 리터럴 원소가 이름: 값이면 필드 이름과 값(아니면 "", nil)
package custom

import "go/ast"

// fieldOf returns the field name and value of an element of a struct
// literal written Name: value; a positional element or a key that is not
// an identifier gives "" and nil.
func fieldOf(el ast.Expr) (string, ast.Expr) {
	kv, _ := el.(*ast.KeyValueExpr)
	if kv == nil {
		return "", nil
	}
	id, _ := kv.Key.(*ast.Ident)
	if id == nil {
		return "", nil
	}
	return id.Name, kv.Value
}
