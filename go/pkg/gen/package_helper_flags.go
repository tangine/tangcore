//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what packageHelperFlags — the shared-helper flags of a package: what any of its documents needs
package gen

import "github.com/tangine/tangcore/go/pkg/ast"

// packageHelperFlags returns the flags of the shared helpers the documents of
// one package need together: collectFlags over one document holding every
// document's cases and internals (the only parts the helper flags read —
// tangdownCaseVerdict comes from the cases and the internals' until clauses).
func packageHelperFlags(docs []*ast.Document) genFlags {
	all := &ast.Document{}
	for _, d := range docs {
		all.Systems = append(all.Systems, d.Systems...)
		all.Cases = append(all.Cases, d.Cases...)
		all.Internals = append(all.Internals, d.Internals...)
	}
	return collectFlags(all)
}
