//ff:func feature=tangdown type=validator control=iteration dimension=2
//ff:what duplicateNameDiags — a case, definition, rule or endpoint name declared by two documents of one package (TGV-030)
package registry

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

// duplicateNameDiags reports every case, definition, rule or endpoint name a document
// of p declares when an earlier document of p already declared the same
// kind of name (TGV-030), at the later declaration (if-else, one level). A
// repeat within one document is TGV-002's (validate), so it is not reported
// again here.
func duplicateNameDiags(p *tangdownPackage) diag.List {
	first := make(map[declaredName]*packageDoc)
	var out diag.List
	for _, d := range p.Docs {
		for _, n := range declaredNames(d.AST) {
			key := declaredName{Kind: n.Kind, Name: n.Name}
			if owner, ok := first[key]; ok && owner != d {
				out = append(out, located(diag.Errorf(diag.CodePackageDuplicate, d.Path, 0, "%s %q is also declared by %s of the same package", n.Kind, n.Name, owner.Path), n.At, ast.Span{}))
			} else if !ok {
				first[key] = d
			}
		}
	}
	return out
}
