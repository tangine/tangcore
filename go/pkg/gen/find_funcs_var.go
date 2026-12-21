//ff:func feature=tangdown type=analyzer control=iteration dimension=2
//ff:what findFuncsVar — finds the package-level Funcs variable and its initializer
package gen

import goast "go/ast"

// findFuncsVar reports whether the package declares a top-level variable
// named Funcs and returns its initializer (nil when declared without one).
func findFuncsVar(files []*goast.File) (goast.Expr, bool) {
	for _, f := range files {
		for _, d := range f.Decls {
			if value, ok := funcsVarInDecl(d); ok {
				return value, true
			}
		}
	}
	return nil, false
}
