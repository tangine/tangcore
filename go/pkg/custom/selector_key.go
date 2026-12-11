//ff:func feature=custom type=util control=selection
//ff:what selectorKey — 패키지 한정 타입(X.Sel)을 열쇠로: X가 파일의 toulmin 이름이면 toulmin.Sel, 그 밖은 ?
package custom

import "go/ast"

// selectorKey keys a qualified type X.Sel by the package X names in this
// file (q): toulmin.<Sel>, whatever alias the file uses; another package
// is "?".
func selectorKey(s *ast.SelectorExpr, q qualifiers) string {
	x, _ := s.X.(*ast.Ident)
	switch {
	case x == nil:
		return "?"
	case x.Name == q.toulmin:
		return "toulmin." + s.Sel.Name
	default:
		return "?"
	}
}
