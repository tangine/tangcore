//ff:func feature=tangdown type=util control=iteration dimension=2
//ff:what checkingGraph.addDoc — adds one document's cases and their checking edges to the graph
package registry

// addDoc adds every case of document d of package p as a vertex (root tells
// whether p is the package being checked) and, for every node with a
// resolvable checking target (checkingTarget), an edge from the case to it.
func (g *checkingGraph) addDoc(p *tangdownPackage, d *packageDoc, root bool) {
	for _, c := range d.AST.Cases {
		key := caseKey(p, d, c.Name)
		g.Vertices[key] = caseVertex{Label: d.Path + "#" + c.Name, Path: d.Path, At: caseNameAt(c), Doc: d, Root: root}
		for _, n := range c.Nodes {
			if dst := checkingTarget(p, d, n); dst != "" {
				g.Edges[key] = append(g.Edges[key], dst)
			}
		}
	}
}
