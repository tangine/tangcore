//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what duplicateDocDiags — a document name declared twice in one package (TGV-031)
package registry

import "github.com/tangine/tangcore/go/pkg/diag"

// duplicateDocDiags reports every document of p whose document name (the
// subject's document part) an earlier document of p already declared
// (TGV-031). It points at the document name in the subject statement
// (Document.SubjectNameSpan; the path alone without a position).
func duplicateDocDiags(p *tangdownPackage) diag.List {
	first := make(map[string]string)
	var out diag.List
	for _, d := range p.Docs {
		if owner, ok := first[d.AST.Subject]; ok {
			out = append(out, located(diag.Errorf(diag.CodeDocumentDuplicate, d.Path, 0, "document name %q is also declared by %s of the same package", d.AST.Subject, owner), d.AST.SubjectNameSpan, d.AST.SubjectSpan))
			continue
		}
		first[d.AST.Subject] = d.Path
	}
	return out
}
