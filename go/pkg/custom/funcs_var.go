//ff:type feature=custom type=model
//ff:what funcsVar — 패키지 수준 Funcs 변수(그 파일·이름·초기값)
package custom

import "go/ast"

// funcsVar is the package-level variable named Funcs: the file it is in
// (for the toulmin alias and positions), its name and its initializer
// (nil when the spec gives it none of its own).
type funcsVar struct {
	file  goFile
	name  *ast.Ident
	value ast.Expr
}
