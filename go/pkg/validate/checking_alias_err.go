//ff:func feature=tangdown type=validator control=sequence
//ff:what checkingAliasErr — one node's alias-qualified checking target: Go-package alias (TGV-028) or a case its TANGDOWN package lacks (TGV-009)
package validate

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

// checkingAliasErr judges node n's `checking alias.case` clause (if-else, one
// level): no clause, an unqualified one or an undeclared alias (TGV-010,
// checkCheckingAliasRefs) is not its concern; an alias that names a Go package
// cannot judge a case (TGV-028); a TANGDOWN package that could not be read (nil
// case set, TGV-032 from the package check) is not looked into; otherwise the
// case must be declared by that package (TGV-009).
func checkingAliasErr(path, caseName string, n ast.Node, declared map[string]bool, tangdownCases map[string]map[string]bool) error {
	if n.Checking == nil || n.Checking.Alias == "" || !aliasDeclared(declared, n.Checking.Alias) {
		return nil
	}
	cases, isTangdown := tangdownCases[n.Checking.Alias]
	if !isTangdown {
		return errAt(path, orStmt(n.Checking.Span, nodeAt(n)), diag.CodeRefKind, "case %q: node %q checks case %q through %q, which names a Go package, not a TANGDOWN package", caseName, n.Name, n.Checking.Name, n.Checking.Alias)
	}
	if cases == nil || cases[n.Checking.Name] {
		return nil
	}
	return errAt(path, orStmt(n.Checking.Span, nodeAt(n)), diag.CodeMissingCase, "case %q: node %q checking target case %q does not exist in TANGDOWN package %q", caseName, n.Name, n.Checking.Name, n.Checking.Alias)
}
