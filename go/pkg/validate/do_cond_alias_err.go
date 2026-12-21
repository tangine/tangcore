//ff:func feature=tangdown type=validator control=sequence
//ff:what doCondAliasErr — one body do condition's `alias`.`case`: Go-package alias (TGV-028) or a case its TANGDOWN package lacks (TGV-009)
package validate

import (
	"github.com/tangine/tangcore/go/pkg/diag"
)

// doCondAliasErr judges the alias-qualified condition case of one provides or
// internal body do statement the way checkingAliasErr judges a `checking
// alias.case` node (if-else, one level): no alias or an undeclared one
// (TGV-010, checkDoCondAliasRefs) is not its concern; an alias that names a Go
// package cannot judge a case (TGV-028); a TANGDOWN package that could not be
// read (nil case set, TGV-032 from the package check) is not looked into;
// otherwise the case must be declared by that package (TGV-009).
func doCondAliasErr(path string, o ownedExec, declared map[string]bool, tangdownCases map[string]map[string]bool) error {
	e := o.Exec
	if e.NodeAlias == "" || !aliasDeclared(declared, e.NodeAlias) {
		return nil
	}
	cases, isTangdown := tangdownCases[e.NodeAlias]
	if !isTangdown {
		return errAt(path, orStmt(e.CondSpan, execAt(e)), diag.CodeRefKind, "%s: do condition case %q is judged through %q, which names a Go package, not a TANGDOWN package", o.Owner, e.Node, e.NodeAlias)
	}
	if cases == nil || cases[e.Node] {
		return nil
	}
	return errAt(path, orStmt(e.CondSpan, execAt(e)), diag.CodeMissingCase, "%s: do condition case %q does not exist in TANGDOWN package %q", o.Owner, e.Node, e.NodeAlias)
}
