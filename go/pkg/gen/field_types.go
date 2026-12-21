//ff:func feature=tangdown type=analyzer control=iteration dimension=2
//ff:what fieldTypes — flattens a parameter/result list into one type expression per value
package gen

import goast "go/ast"

// fieldTypes flattens fl into one type per value, so `a, b T` counts twice.
func fieldTypes(fl *goast.FieldList) []goast.Expr {
	if fl == nil {
		return nil
	}
	var types []goast.Expr
	for _, f := range fl.List {
		for range max(1, len(f.Names)) {
			types = append(types, f.Type)
		}
	}
	return types
}
