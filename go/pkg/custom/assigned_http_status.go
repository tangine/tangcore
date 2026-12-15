//ff:func feature=custom type=rule control=iteration dimension=1
//ff:what assignedHTTPStatus — recognize later writes to known ServiceError values.
package custom

import "go/ast"

func assignedHTTPStatus(n ast.Node, alias string, local bool, vars map[string]bool) bool {
	switch v := n.(type) {
	case *ast.ValueSpec:
		for i, id := range v.Names {
			vars[id.Name] = serviceValue(v.Type, alias, local) || (i < len(v.Values) && serviceValue(v.Values[i], alias, local))
		}
	case *ast.AssignStmt:
		for i, x := range v.Lhs {
			if id, ok := x.(*ast.Ident); ok && i < len(v.Rhs) && serviceValue(v.Rhs[i], alias, local) {
				vars[id.Name] = true
			}
			if sel, ok := x.(*ast.SelectorExpr); ok && sel.Sel.Name == "Status" {
				if id, ok := sel.X.(*ast.Ident); ok && vars[id.Name] {
					return true
				}
			}
		}
	}
	return false
}
