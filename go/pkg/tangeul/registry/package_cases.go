//ff:func feature=tangdown type=util control=iteration dimension=2
//ff:what packageCases — the case names declared by every document of a package
package registry

// packageCases returns the set of case names the documents of p declare.
func packageCases(p *tangdownPackage) map[string]bool {
	set := make(map[string]bool)
	for _, d := range p.Docs {
		for _, c := range d.AST.Cases {
			set[c.Name] = true
		}
	}
	return set
}
