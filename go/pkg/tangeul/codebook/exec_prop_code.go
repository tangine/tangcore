//ff:func feature=tangdown type=util control=selection
//ff:what ExecPropCode — map an ast.ExecKind (do/undo/run) to its Edge PropCode
package codebook

import (
	"fmt"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// ExecPropCode maps an ast.ExecKind to the PropCode of its execution Edge
// (§2.3): DoExec→PropDo, UndoExec→PropUndo, RunExec→PropRun. An unrecognized
// kind is a hard error — never a silent fallback.
func ExecPropCode(k ast.ExecKind) (tangine.PropCode, error) {
	switch k {
	case ast.DoExec:
		return tangine.PropDo, nil
	case ast.UndoExec:
		return tangine.PropUndo, nil
	case ast.RunExec:
		return tangine.PropRun, nil
	default:
		return 0, fmt.Errorf("tangeul/codebook: unknown ast.ExecKind %d", int(k))
	}
}
