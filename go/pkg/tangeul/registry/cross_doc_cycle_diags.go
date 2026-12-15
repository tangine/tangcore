//ff:func feature=tango type=validator control=iteration dimension=2
//ff:what crossDocCycleDiags — checking cycles across documents and packages that touch the checked package (TGV-027)
package registry

import (
	"sort"

	"github.com/toulminhq/tangocore/go/pkg/diag"
	"github.com/toulminhq/tangocore/go/pkg/validate"
)

// crossDocCycleDiags builds one checking graph over every document of every
// package l read (addDoc, packages in absolute-path order) and reports each
// cycle validate.DetectNameCycle finds that spans documents — of one package
// or of several — and touches root, the checked package (cycleDiag). A cycle
// inside one document is the single-document rule's (TGV-027 from validate).
func crossDocCycleDiags(l *packageLoader, root *tangoPackage) diag.List {
	g := &checkingGraph{Edges: make(map[string][]string), Vertices: make(map[string]caseVertex)}
	dirs := make([]string, 0, len(l.pkgs))
	for abs := range l.pkgs {
		dirs = append(dirs, abs)
	}
	sort.Strings(dirs)
	for _, abs := range dirs {
		p := l.pkgs[abs]
		for _, d := range p.Docs {
			g.addDoc(p, d, p == root)
		}
	}
	var out diag.List
	for _, cyc := range validate.DetectNameCycle(g.Edges) {
		if d, ok := cycleDiag(g, cyc); ok {
			out = append(out, d)
		}
	}
	return out
}
