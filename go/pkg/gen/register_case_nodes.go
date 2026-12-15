//ff:func feature=tango type=codegen control=iteration dimension=2
//ff:what registerCaseNodes — writes one rule registration statement per case node
package gen

import (
	"fmt"
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// registerCaseNodes writes one g.Rule/Counter/Except(...) registration
// statement per case node, in document order, chaining
// With/Qualifier/Grounds/Level clauses — one With per definition term, then one
// With(toulmin.InSpec{…}) per `{…}` rule argument (ruleArgs; doInSpecExpr — a
// ctx reference at any depth is a toulmin.CtxRef the rule resolves against the
// Context it is evaluated with) — and returns the node name
// -> Go variable map later steps use to attach defeat and supersede edges.
func registerCaseNodes(w *strings.Builder, gc *genContext, c ast.Case) map[string]nodeInfo {
	nodes := make(map[string]nodeInfo, len(c.Nodes))
	for _, n := range c.Nodes {
		v := goIdent(n.Name)
		fmt.Fprintf(w, "\t%s := g.%s(%s)", v, roleMethod(n.Role), nodeFn(gc, n))
		with := n.With
		grounds := n.Grounds
		if rule, ok := gc.Rules[n.Name]; ok {
			with = appendUniqueStrings(with, rule.With...)
			grounds = appendUniqueStrings(grounds, rule.Grounds...)
		}
		for _, term := range with {
			fmt.Fprintf(w, ".With(%s)", withArg(gc, term))
		}
		for _, a := range ruleArgs(gc, n) {
			fmt.Fprintf(w, ".With(%s)", doInSpecExpr(a))
		}
		if q := n.Quantifier; q != nil {
			method := "All"
			if q.Mode == "any" {
				method = "Any"
			}
			fmt.Fprintf(w, ".%s(%q, %q)", method, q.List, q.Item)
		}
		if n.Qualified != nil {
			fmt.Fprintf(w, ".Qualifier(%s)", formatFloat(*n.Qualified))
		}
		if len(grounds) > 0 {
			fmt.Fprintf(w, ".Grounds(%s)", groundsArg(grounds))
		}
		if n.Level != ast.LevelUnset {
			fmt.Fprintf(w, ".Level(%s)", levelArg(n.Level))
		}
		fmt.Fprintln(w)
		nodes[n.Name] = nodeInfo{Var: v, Node: n}
	}
	return nodes
}
