//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what caseLineIndex — maps each case name to its declared name span
package validate

import "github.com/toulminhq/tangocore/go/pkg/ast"

// caseLineIndex maps every case name in doc to the span of its declared name (its
// head statement when the name has none).
func caseLineIndex(doc *ast.Document) map[string]ast.Span {
	idx := make(map[string]ast.Span, len(doc.Cases))
	for _, c := range doc.Cases {
		idx[c.Name] = orStmt(c.NameSpan, caseAt(c))
	}
	return idx
}
