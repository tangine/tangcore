//ff:func feature=tango type=codegen control=selection
//ff:what doCondExpr — the Go condition under which a do statement fires, from its case verdict variable
package gen

import "github.com/toulminhq/tangocore/go/pkg/ast"

// doCondExpr returns the Go condition under which do statement e fires, given
// its condition case's verdict variable v: "" (always fires) for an
// unconditional do (v ""), "v <= 0" for unless (the case is not established),
// "v > 0" for when, and with a certainty gate "v > 0 && <gate>" — the gate
// compares the verdict (certaintyExpr) on top of the case being established,
// as the gate did on an established node before. An unless never has a gate
// (the parsers and validate reject it).
func doCondExpr(v string, e ast.Exec) string {
	switch {
	case v == "":
		return ""
	case e.Unless:
		return v + " <= 0"
	case e.Certainty != nil:
		return v + " > 0 && " + certaintyExpr(v, e.Certainty)
	default:
		return v + " > 0"
	}
}
