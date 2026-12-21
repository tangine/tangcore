//ff:func feature=tangdown type=analyzer control=iteration dimension=2
//ff:what funcsVarInDecl — finds a Funcs variable in one top-level declaration
package gen

import (
	goast "go/ast"
	"go/token"
)

// funcsVarInDecl reports whether d is a var declaration naming Funcs and
// returns that name's initializer (nil when it has none).
func funcsVarInDecl(d goast.Decl) (goast.Expr, bool) {
	gd, ok := d.(*goast.GenDecl)
	if !ok || gd.Tok != token.VAR {
		return nil, false
	}
	for _, s := range gd.Specs {
		vs := s.(*goast.ValueSpec)
		for i, n := range vs.Names {
			if n.Name != "Funcs" {
				continue
			}
			if i < len(vs.Values) {
				return vs.Values[i], true
			}
			return nil, true
		}
	}
	return nil, false
}
