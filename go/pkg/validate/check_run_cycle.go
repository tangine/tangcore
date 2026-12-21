//ff:func feature=tangdown type=validator control=sequence
//ff:what checkRunCycle — rejects circular case->case run cascade composition
package validate

import "github.com/tangine/tangcore/go/pkg/ast"

// checkRunCycle rejects a cyclic `run <case> when <node>` cascade graph
// (case A running case B running ... case A).
func checkRunCycle(doc *ast.Document) []error {
	edges := buildRunEdges(doc)
	lines := caseLineIndex(doc)
	return detectNameCycles(doc.Path, "run", caseNames(doc), edges, func(name string) ast.Span { return lines[name] })
}
