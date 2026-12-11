//ff:func feature=custom type=util control=sequence
//ff:what isUnmarshalCall — 식이 <json|yaml|toml|xml>.Unmarshal(...) 호출인지(파일이 부르는 이름으로)
package custom

import "go/ast"

// isUnmarshalCall reports whether e calls Unmarshal of a package named in
// unmarshalPkgs, by the name the file calls it.
func isUnmarshalCall(e ast.Expr) bool {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Unmarshal" {
		return false
	}
	x, ok := sel.X.(*ast.Ident)
	return ok && unmarshalPkgs[x.Name]
}
