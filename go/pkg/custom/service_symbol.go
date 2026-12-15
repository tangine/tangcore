//ff:func feature=custom type=rule control=iteration dimension=1
//ff:what serviceSymbol — resolve a tangostd/errors reference by its import path.
package custom

import "go/ast"

func serviceSymbol(expr ast.Expr, alias string, local bool) string {
	switch v := ast.Unparen(expr).(type) {
	case *ast.SelectorExpr:
		if id, ok := v.X.(*ast.Ident); ok && id.Name == alias {
			return v.Sel.Name
		}
	case *ast.Ident:
		if local || alias == "." {
			return v.Name
		}
	}
	return ""
}
