//ff:func feature=tango type=util control=sequence
//ff:what execFlags — build the Edge flags and optional GATE16 from an exec's once/certainty
package stream

import (
	"github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/codebook"
)

// execFlags returns a partial EdgePacket carrying the flag word (F_ONCE) and, for
// an `if <op> <N>% certain` clause, F_GATE plus a GATE16 (§3.2). The caller fills
// in the PropCode, src, dst and span.
func execFlags(x ast.Exec) (toulmin.EdgePacket, error) {
	var ep toulmin.EdgePacket
	if x.Once {
		ep.Flags |= toulmin.EdgeFlagOnce
	}
	if x.Certainty != nil {
		op, err := codebook.GateOpFromAST(x.Certainty.Op)
		if err != nil {
			return toulmin.EdgePacket{}, err
		}
		ep.Flags |= toulmin.EdgeFlagGate
		g := toulmin.Gate{Op: op, Percent: uint8(x.Certainty.Percent)}
		ep.Gate = &g
	}
	return ep, nil
}
