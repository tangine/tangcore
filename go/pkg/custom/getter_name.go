//ff:func feature=custom type=util control=selection
//ff:what getterName — 식이 받는 값의 Get*·Find* 메서드 호출이면 그 이름(Get·Find 뒤는 끝이거나 대문자), import한 패키지의 함수면 ""
package custom

import (
	"go/ast"
	"strings"
	"unicode"
)

// getterName returns the method name when e calls a method named Get or
// Find, or starting with Get or Find and an upper-case letter (GetUser,
// FindByID; not Getenv), on a value; a call on a name in pkgs (an
// imported package) or any other expression gives "".
func getterName(e ast.Expr, pkgs map[string]bool) string {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return ""
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	rest, found := strings.CutPrefix(sel.Sel.Name, "Get")
	if !found {
		rest, found = strings.CutPrefix(sel.Sel.Name, "Find")
	}
	x, isName := sel.X.(*ast.Ident)
	switch {
	case !found, rest != "" && !unicode.IsUpper([]rune(rest)[0]):
		return ""
	case isName && pkgs[x.Name]:
		return ""
	}
	return sel.Sel.Name
}
