//ff:func feature=tangdown type=util control=sequence
//ff:what caseTarget — the package and document declaring a case a document names, across documents and packages
package registry

// caseTarget returns the package and the document declaring the case name
// that document d of package p names, unqualified (alias "") or qualified
// with a See alias: an unqualified case is looked up across every document
// of p, an alias-qualified one in the TANGDOWN package the alias names (as
// checkingTarget does). ok is false when the alias names no TANGDOWN package
// or the case is not declared there — the document rules report those
// (TGV-009, TGV-028, TGV-032).
func caseTarget(p *tangdownPackage, d *packageDoc, alias, name string) (*tangdownPackage, *packageDoc, bool) {
	target := p
	if alias != "" {
		target = d.Tangdown[alias]
	}
	if target == nil {
		return nil, nil, false
	}
	owner := caseOwner(target, name)
	if owner == nil {
		return nil, nil, false
	}
	return target, owner, true
}
