//ff:func feature=custom type=rule control=iteration dimension=1
//ff:what httpStatusNode — identify HTTP-bearing ServiceError creation, including import aliases.
package custom

import "go/ast"

func httpStatusNode(n ast.Node, alias string, local bool) bool {
	switch v := n.(type) {
	case *ast.CallExpr:
		switch serviceSymbol(v.Fun, alias, local) {
		case "New", "Wrap", "Response":
			return true
		}
	case *ast.CompositeLit:
		if serviceSymbol(v.Type, alias, local) != "ServiceError" {
			return false
		}
		for _, elt := range v.Elts {
			kv, ok := elt.(*ast.KeyValueExpr)
			if !ok {
				return true
			}
			if key, ok := kv.Key.(*ast.Ident); ok && key.Name == "Status" {
				return true
			}
		}
	}
	return false
}
