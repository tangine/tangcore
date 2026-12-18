//ff:func feature=tango type=validator control=iteration dimension=2
//ff:what fixedEdgeWarnings reports positive rates blocked by the initial edge bound.
package validate

import (
	"github.com/toulminhq/tangocore/go/internal/check"
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func fixedEdgeWarnings(doc *ast.Document) diag.List {
	var out diag.List
	for _, c := range doc.Cases {
		for _, a := range c.Attacks {
			if a.Growth == nil && a.Decay == nil {
				continue
			}
			base, limit, rate, kind := 1., a.Ceiling, a.Growth, "maximum"
			if a.Force != nil {
				base = *a.Force
			}
			if a.Decay != nil {
				limit, rate, kind = a.Floor, a.Decay, "minimum"
			}
			bound := map[string]float64{"minimum": 0, "maximum": 2}[kind]
			if limit != nil {
				bound = *limit
			}
			if violates(check.CheckingFixededge, map[string]any{"atLimit": base == bound, "positiveRate": *rate > 0}) {
				out = append(out, warnAt(doc.Path, attackAt(a), diag.CodeFixedEdge, "%s → %s: %s equals initial strength (%.6g%%), so the tick rate has no effect", a.Attacker, a.Target, kind, 100*base))
			}
		}
	}
	return out
}
