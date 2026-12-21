//ff:func feature=tangdown type=util control=selection
//ff:what GateOpFromAST — map an ast.Certainty.Op string to its tangine.GateOp
package codebook

import (
	"fmt"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

// GateOpFromAST maps a canonical ast.Certainty.Op string ("at least", "above",
// "less than", "at most") to its tangine.GateOp (§3.2). An unrecognized string is
// a hard error — never a silent fallback.
func GateOpFromAST(op string) (tangine.GateOp, error) {
	switch op {
	case "at least":
		return tangine.GateAtLeast, nil
	case "above":
		return tangine.GateAbove, nil
	case "less than":
		return tangine.GateLessThan, nil
	case "at most":
		return tangine.GateAtMost, nil
	default:
		return 0, fmt.Errorf("tangeul/codebook: unknown Certainty op %q", op)
	}
}
