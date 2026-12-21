//ff:func feature=tangdown type=util control=selection
//ff:what ExecKindFromProp — map an execution PropCode back to its ast.ExecKind
package codebook

import (
	"fmt"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// ExecKindFromProp maps an execution-edge PropCode back to its ast.ExecKind
// (§2.3), the inverse of ExecPropCode. Only PropDo/PropUndo/PropRun are
// execution edges; any other PropCode is a hard error — never a silent
// fallback.
func ExecKindFromProp(p tangine.PropCode) (ast.ExecKind, error) {
	switch p {
	case tangine.PropDo:
		return ast.DoExec, nil
	case tangine.PropUndo:
		return ast.UndoExec, nil
	case tangine.PropRun:
		return ast.RunExec, nil
	default:
		return 0, fmt.Errorf("tangeul/codebook: tangine.PropCode 0x%04X is not an execution edge", uint16(p))
	}
}
