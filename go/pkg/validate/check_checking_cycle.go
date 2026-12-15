//ff:func feature=tango type=validator control=sequence
//ff:what checkCheckingCycle — rejects circular case->case "checking" composition
package validate

import "github.com/toulminhq/tangocore/go/pkg/ast"

// checkCheckingCycle rejects a cyclic `checking <case>` composition graph
// (case A checking case B checking ... case A).
func checkCheckingCycle(doc *ast.Document) []error {
	edges := buildCheckingEdges(doc)
	lines := caseLineIndex(doc)
	return detectNameCycles(doc.Path, "checking", caseNames(doc), edges, func(name string) ast.Span { return lines[name] })
}
