//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what newIdentIndex — builds the identIndex lookups for one document
package validate

import "github.com/tangine/tangcore/go/pkg/ast"

// newIdentIndex indexes doc's Definitions (term -> `with` identifier, the
// first declaration winning), its tangdown:Rules entries and its case names.
func newIdentIndex(doc *ast.Document, pkgCases map[string]bool) identIndex {
	idx := identIndex{defArg: make(map[string]string), rules: make(map[string]ast.InlineRule), cases: knownCases(doc, pkgCases)}
	for _, d := range doc.Defs {
		if _, ok := idx.defArg[d.Name]; !ok && d.Kind != ast.StructDef {
			idx.defArg[d.Name] = defIdent(d)
		}
	}
	for _, r := range doc.Rules {
		if _, ok := idx.rules[r.Name]; !ok {
			idx.rules[r.Name] = r
		}
	}
	return idx
}
