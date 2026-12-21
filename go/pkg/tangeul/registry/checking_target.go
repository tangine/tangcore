//ff:func feature=tangdown type=util control=sequence
//ff:what checkingTarget — the checking-graph key of the case a node checks, across documents and packages
package registry

import "github.com/tangine/tangcore/go/pkg/ast"

// checkingTarget returns the checking-graph key (caseKey) of the case node n
// of document d of package p checks (if-else, one level): an unqualified case
// is looked up across every document of p (the same package), an
// alias-qualified one in the TANGDOWN package the alias names. It returns ""
// when n checks nothing, the alias names no TANGDOWN package, or the case is not
// declared — those are reported by the document rules, not as graph edges.
func checkingTarget(p *tangdownPackage, d *packageDoc, n ast.Node) string {
	if n.Checking == nil {
		return ""
	}
	target := p
	if n.Checking.Alias != "" {
		target = d.Tangdown[n.Checking.Alias]
	}
	if target == nil {
		return ""
	}
	owner := caseOwner(target, n.Checking.Name)
	if owner == nil {
		return ""
	}
	return caseKey(target, owner, n.Checking.Name)
}
