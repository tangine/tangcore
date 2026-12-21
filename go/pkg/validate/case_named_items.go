//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what caseNamedItems — a case's name, required fields, nodes and their references as namedItems
package validate

import "github.com/tangine/tangcore/go/pkg/ast"

// caseNamedItems returns c's name, required fields, every node name with its
// using / checking references, with terms and grounds, and every do / undo
// function reference as namedItems.
func caseNamedItems(c ast.Case) []namedItem {
	out := []namedItem{{"case name", c.Name, orStmt(c.NameSpan, caseAt(c))}}
	out = append(out, requireNamedItems(c.Requires)...)
	for _, n := range c.Nodes {
		out = append(out, namedItem{"node name", n.Name, orStmt(n.NameSpan, nodeAt(n))})
		out = append(out, refNamedItems("function reference", n.Using, nodeAt(n))...)
		out = append(out, refNamedItems("checking reference", n.Checking, nodeAt(n))...)
		out = append(out, termsNamedItems("with term", n.With, nodeAt(n))...)
		out = append(out, termsNamedItems("grounds name", n.Grounds, nodeAt(n))...)
	}
	for _, e := range c.Execs {
		out = append(out, refNamedItems("function reference", e.Func, execAt(e))...)
	}
	return out
}
