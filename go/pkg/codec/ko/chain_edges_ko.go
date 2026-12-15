//ff:func feature=tango type=parser control=iteration dimension=2
//ff:what chainEdgesKo — desugar a supersede chain into all earlier→later edges (first edge keeps Chain)
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

// chainEdgesKo desugars a supersede chain (left = higher priority; names are
// its name tokens in it) into every earlier→later pair, each with the
// statement position of it and the spans of its own two names; the first
// edge keeps the chain's names for the codec round trip.
func chainEdgesKo(names []tokKo, it scan.Item) []ast.Supersede {
	edges := make([]ast.Supersede, 0, len(names)*(len(names)-1)/2)
	for i := 0; i < len(names); i++ {
		for j := i + 1; j < len(names); j++ {
			edges = append(edges, supersedeAtKo(names[i], names[j], it))
		}
	}
	edges[0].Chain = make([]string, len(names))
	for i, t := range names {
		edges[0].Chain[i] = t.Parts[0]
	}
	return edges
}
