//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what expandSupersedeChain — desugar a priority chain into every earlier-to-later supersede edge
package parser

import "github.com/tangine/tangcore/go/pkg/ast"

// expandSupersedeChain returns the transitive closure of the chain as pair
// edges in canonical (i, j>i) order. The first edge carries a copy of the full
// chain so renderers can restore the chain surface form. Every edge has the
// statement position of the chain item it and, as its name spans, the spans
// of its own two names in the chain (spans, parallel to names).
func expandSupersedeChain(names []string, spans []ast.Span, it item) []ast.Supersede {
	edges := make([]ast.Supersede, 0, len(names)*(len(names)-1)/2)
	for i := 0; i < len(names); i++ {
		for j := i + 1; j < len(names); j++ {
			e := ast.Supersede{Superseder: names[i], Superseded: names[j], Line: it.Line, SupersederSpan: spans[i], SupersededSpan: spans[j]}
			e.Col, e.EndLine, e.EndCol = stmtPos(it)
			edges = append(edges, e)
		}
	}
	if len(edges) > 0 {
		edges[0].Chain = append([]string(nil), names...)
	}
	return edges
}
