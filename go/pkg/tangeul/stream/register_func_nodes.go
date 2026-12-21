//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what registerFuncNodes — record each Func node's package alias and name for later resolution
package stream

import (
	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

// registerFuncNodes records every materialized Func node of a statement into the
// funcRef map: its package alias TID (from the F_FUNC slot) and its name (its
// label), so a referring node/edge can rebuild the ast.Ref.
func registerFuncNodes(d *dec, funcNodes []tangine.NodePacket, labels map[tangine.TID][]string) {
	for _, fn := range funcNodes {
		var alias tangine.TID
		if fn.Func != nil {
			alias = tangine.TID(fn.Func.Alias)
		}
		d.funcRef[tangine.TID(fn.TID)] = funcInfo{alias: alias, name: firstLabel(labels, tangine.TID(fn.TID))}
	}
}
