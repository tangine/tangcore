//ff:func feature=tangdown type=validator control=iteration dimension=2
//ff:what funcAliasSites — every function a document calls through a package alias, in document order
package validate

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// funcAliasSites lists every alias-qualified function doc calls, in document
// order: a definition's `as` Spec factory, a tangdown:Rules entry's `uses`
// function (ruleCallAliases), a case node's `uses` function, a case exec's function, and
// the do/undo function of every provides and internal body statement.
func funcAliasSites(doc *ast.Document) []aliasSite {
	var sites []aliasSite
	for _, d := range doc.Defs {
		if d.SpecRef != nil && d.SpecRef.Alias != "" {
			sites = append(sites, aliasSite{Alias: d.SpecRef.Alias, At: orStmt(d.SpecRef.Span, defAt(d)), Owner: fmt.Sprintf("definition %q", d.Name)})
		}
	}
	for _, r := range doc.Rules {
		for _, a := range ruleCallAliases(r) {
			sites = append(sites, aliasSite{Alias: a, At: ruleAt(r), Owner: fmt.Sprintf("rule %q", r.Name)})
		}
	}
	for _, c := range doc.Cases {
		for _, n := range c.Nodes {
			if n.Using != nil && n.Using.Alias != "" {
				sites = append(sites, aliasSite{Alias: n.Using.Alias, At: orStmt(n.Using.Span, nodeAt(n)), Owner: fmt.Sprintf("case %q: node %q", c.Name, n.Name)})
			}
		}
		for _, e := range c.Execs {
			if e.Func != nil && e.Func.Alias != "" {
				sites = append(sites, aliasSite{Alias: e.Func.Alias, At: orStmt(e.Func.Span, execAt(e)), Owner: fmt.Sprintf("case %q: exec", c.Name)})
			}
		}
	}
	for _, o := range bodyExecs(doc) {
		if f := o.Exec.Func; f != nil && f.Alias != "" {
			sites = append(sites, aliasSite{Alias: f.Alias, At: orStmt(f.Span, execAt(o.Exec)), Owner: o.Owner})
		}
	}
	return sites
}
