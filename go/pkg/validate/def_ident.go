//ff:func feature=tangdown type=util control=selection
//ff:what defIdent — the package-level identifier gen derives for a Definition's value (const, Spec var or struct type)
package validate

import (
	"github.com/tangine/tangcore/go/pkg/ast"
)

// defIdent returns the identifier a `with` clause naming d resolves to and,
// for a const with an `as` clause, which also carries a Spec var: a struct
// becomes its exported type name, a string list / file Definition a
// <name>Spec var, a const <name> (or <name>Spec when it has a SpecRef).
func defIdent(d ast.Definition) string {
	switch {
	case d.Kind == ast.StructDef:
		return goIdentExported(d.Name)
	case d.Kind == ast.StringListDef || d.Kind == ast.FileSpecDef || d.SpecRef != nil:
		return goIdent(d.Name) + "Spec"
	default:
		return goIdent(d.Name)
	}
}
