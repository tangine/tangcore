//ff:func feature=custom type=util control=selection
//ff:what exprKey — 이름이나 선택자 사슬(s.items)을 비교용 글자로, 그 밖의 식은 ""
package custom

import "go/ast"

// exprKey returns the text of e when it is a name or a chain of
// selectors on a name (x, s.items, a.b.c), for matching an index with
// its guard (TSV-018); any other expression gives "".
func exprKey(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		if x := exprKey(e.X); x != "" {
			return x + "." + e.Sel.Name
		}
	case *ast.ParenExpr:
		return exprKey(e.X)
	}
	return ""
}
