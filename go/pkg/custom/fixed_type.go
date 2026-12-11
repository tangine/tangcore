//ff:func feature=custom type=util control=selection
//ff:what fixedType — 타입 식이 맵이거나 고정 크기 배열인지([...]T·[N]T)
package custom

import "go/ast"

// fixedType reports whether t is a map type or an array type with a
// length ([N]T, [...]T), as opposed to a slice.
func fixedType(t ast.Expr) bool {
	switch t := t.(type) {
	case *ast.MapType:
		return true
	case *ast.ArrayType:
		return t.Len != nil
	}
	return false
}
