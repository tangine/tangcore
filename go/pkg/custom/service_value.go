//ff:func feature=custom type=rule control=selection
//ff:what serviceValue — identify a ServiceError declaration or allocation without loading packages.
package custom

import "go/ast"

func serviceValue(expr ast.Expr, alias string, local bool) bool {
	switch v := ast.Unparen(expr).(type) {
	case *ast.StarExpr:
		return serviceValue(v.X, alias, local)
	case *ast.UnaryExpr:
		return serviceValue(v.X, alias, local)
	case *ast.CompositeLit:
		return serviceValue(v.Type, alias, local)
	case *ast.CallExpr:
		id, ok := v.Fun.(*ast.Ident)
		return ok && id.Name == "new" && len(v.Args) == 1 && serviceValue(v.Args[0], alias, local)
	}
	return serviceSymbol(expr, alias, local) == "ServiceError"
}
