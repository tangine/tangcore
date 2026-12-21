//ff:func feature=tangdown type=util control=selection
//ff:what GateOpToAST — map a tangine.GateOp back to its ast.Certainty.Op string
package codebook

import (
	"fmt"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

// GateOpToAST maps a tangine.GateOp back to its canonical ast.Certainty.Op string
// (§3.2), the inverse of GateOpFromAST. An unrecognized op is a hard error —
// never a silent fallback.
func GateOpToAST(op tangine.GateOp) (string, error) {
	switch op {
	case tangine.GateAtLeast:
		return "at least", nil
	case tangine.GateAbove:
		return "above", nil
	case tangine.GateLessThan:
		return "less than", nil
	case tangine.GateAtMost:
		return "at most", nil
	default:
		return "", fmt.Errorf("tangeul/codebook: unknown tangine.GateOp %d", uint8(op))
	}
}
