//ff:func feature=tangdown type=util control=iteration dimension=2
//ff:what packageLoader.linkSees — resolves every See reference of every document of a package
package registry

// linkSees resolves every See reference of every document of p (linkSee),
// in document and declaration order.
func (l *packageLoader) linkSees(p *tangdownPackage) {
	for _, d := range p.Docs {
		for _, s := range d.AST.Sees {
			l.linkSee(p, d, s)
		}
	}
}
