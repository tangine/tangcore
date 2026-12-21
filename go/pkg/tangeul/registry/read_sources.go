//ff:func feature=registry type=parser control=iteration dimension=1
//ff:what readSources — read an ordered list of package members, preserving physical paths
package registry

func readSources(dir, abs string, files []string) *tangdownPackage {
	p := &tangdownPackage{Dir: dir, Abs: abs}
	for _, name := range files {
		d, diags := ReadDocument(name)
		p.Diags = append(p.Diags, diags...)
		if d != nil {
			p.Docs = append(p.Docs, &packageDoc{Path: d.Path, AST: d, Tangdown: make(map[string]*tangdownPackage)})
		}
	}
	return p
}
