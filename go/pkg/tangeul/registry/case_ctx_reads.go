//ff:func feature=tangdown type=util control=iteration dimension=2
//ff:what caseCtxReads — the context keys judging a case reads: its nodes' rule arguments, through the cases it checks
package registry

// caseCtxReads returns the context keys judging case name of document d of
// package p reads (nodeCtxReads for each node): the `{…}` arguments of its
// nodes and of the rule declarations they name, and those of every case a
// node checks, across documents and packages. seen holds the cases already
// walked (caseKey), so a case is read once and a checking cycle (TGV-027)
// ends. The case's own `required` lines are not reads: they only record a
// field (gen keeps them as documentation).
func caseCtxReads(p *tangdownPackage, d *packageDoc, name string, seen map[string]bool) []ctxRead {
	key := caseKey(p, d, name)
	if seen[key] {
		return nil
	}
	seen[key] = true
	var out []ctxRead
	for _, c := range d.AST.Cases {
		if c.Name != name {
			continue
		}
		for _, n := range c.Nodes {
			out = append(out, nodeCtxReads(p, d, name, n, seen)...)
		}
	}
	return out
}
