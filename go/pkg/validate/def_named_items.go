//ff:func feature=tangdown type=util control=iteration dimension=2
//ff:what defNamedItems — Definition terms, their fields and `as` SpecRefs as namedItems
package validate

import "github.com/tangine/tangcore/go/pkg/ast"

// defNamedItems returns every Definition term, its struct fields and its
// `as` SpecRef as namedItems.
func defNamedItems(defs []ast.Definition) []namedItem {
	var out []namedItem
	for _, d := range defs {
		out = append(out, namedItem{"Definitions term", d.Name, orStmt(d.NameSpan, defAt(d))})
		out = append(out, refNamedItems("spec reference", d.SpecRef, defAt(d))...)
		for _, f := range d.Fields {
			out = append(out, namedItem{"field name", f.Name, orStmt(f.NameSpan, fieldAt(f))})
		}
	}
	return out
}
