//ff:func feature=tango type=util control=iteration dimension=1
//ff:what nodeRegRefs — identifiers a node's generated registration statement references
package validate

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// nodeRegRefs returns the identifiers the node's `v := g.Rule(fn).With(...)
// .Level(...)` statement references, except fn when fn is the node's own
// variable name (the usual same-named rule, which is legal in Go because the
// right-hand side is resolved before the variable is declared).
func nodeRegRefs(n ast.Node, idx identIndex) []string {
	var refs []string
	if fn := nodeFnRoot(n, idx); fn != goIdent(n.Name) {
		refs = append(refs, fn)
	}
	terms := n.With
	if r, ok := idx.rules[n.Name]; ok {
		terms = append(append([]string{}, terms...), r.With...)
	}
	for _, t := range terms {
		refs = append(refs, withIdent(t, idx))
	}
	if n.Level != ast.LevelUnset {
		refs = append(refs, "toulmin")
	}
	return refs
}
