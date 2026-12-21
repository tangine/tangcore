//ff:func feature=tangdown type=analyzer control=iteration dimension=2
//ff:what fnKind — classifies a Funcs entry's Fn by the signature of the top-level function it names
package gen

import goast "go/ast"

// fnKind classifies Fn when it names a top-level function of the package;
// any other expression (a variable, a selector, a literal) is unknown.
func fnKind(fn goast.Expr, files []*goast.File) funcKind {
	id, ok := fn.(*goast.Ident)
	if !ok {
		return funcKindUnknown
	}
	for _, f := range files {
		for _, d := range f.Decls {
			fd, ok := d.(*goast.FuncDecl)
			if ok && fd.Recv == nil && fd.Name.Name == id.Name {
				return signatureKind(fd.Type)
			}
		}
	}
	return funcKindUnknown
}
