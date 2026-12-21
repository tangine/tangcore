//ff:func feature=tangdown type=parser control=selection
//ff:what renderNode — render a case node registration (`` `X` is a/an <role> rule [using|checking ...] [qualified F] [, level ...]``)
package en

import (
	"strconv"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// renderNode renders a case node back to "`<name>` is <a|an> <role> rule" plus its
// optional trailing clauses: "using <ref>" with its "with `t` and `u` and {…}" sub-clause
// (renderWith; an argument without a surface form is an error), "qualified
// <float>" and "grounded on" list; or "checking <case-ref>" (alias-qualified
// when Checking.Alias is set) — or nothing, the canonical binding of a
// Rules-declared predicate — followed by its with, grounded on and qualified
// clauses (parseNodeMods); then ", level fail|review". The article is "an" for
// an except rule and "a" otherwise. It inverts parseNodeItem/applyNodeClause.
func renderNode(n ast.Node) (string, error) {
	article, role := "a", "general rule"
	switch n.Role {
	case ast.CounterRule:
		role = "counter rule"
	case ast.ExceptRule:
		article, role = "an", "except rule"
	}
	s := "`" + n.Name + "` is " + article + " " + role
	with, err := renderWith(n.With, n.Args)
	if err != nil {
		return "", err
	}
	grounds := ""
	if len(n.Grounds) > 0 {
		grounds = " grounded on " + renderBacktickNames(n.Grounds)
	}
	qual := ""
	if n.Qualified != nil {
		qual = " qualified " + strconv.FormatFloat(*n.Qualified, 'g', -1, 64)
	}
	switch {
	case n.Using != nil:
		s += " using " + renderRef(*n.Using) + with + qual + grounds
	case n.Checking != nil:
		s += " checking " + renderRef(*n.Checking)
		if q := n.Quantifier; q != nil {
			s += " for " + q.Mode + " `" + q.Item + "` in ctx[" + strconv.Quote(q.List) + "]"
		}
		s += with + grounds + qual
	default:
		s += with + grounds + qual
	}
	if n.Level != ast.LevelUnset {
		word := "fail"
		if n.Level == ast.LevelReview {
			word = "review"
		}
		s += ", level " + word
	}
	return s, nil
}
