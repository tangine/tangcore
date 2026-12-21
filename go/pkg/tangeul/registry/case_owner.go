//ff:func feature=tangdown type=util control=iteration dimension=2
//ff:what caseOwner — the document of a package that declares a case name
package registry

// caseOwner returns the first document of p (in file name order) declaring
// a case named name, or nil.
func caseOwner(p *tangdownPackage, name string) *packageDoc {
	for _, d := range p.Docs {
		for _, c := range d.AST.Cases {
			if c.Name == name {
				return d
			}
		}
	}
	return nil
}
