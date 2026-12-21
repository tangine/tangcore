//ff:func feature=tangdown type=util control=selection
//ff:what LevelFromAST — map an ast.Level to its 2-bit LevelCode, erroring on unknown
package codebook

import (
	"fmt"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// LevelFromAST maps an ast.Level to its codebook LevelCode (§5.5). It preserves
// LevelUnset verbatim (no default injection — the unwritten level is itself
// information). An unrecognized Level is a hard error — never a silent fallback.
func LevelFromAST(l ast.Level) (tangine.LevelCode, error) {
	switch l {
	case ast.LevelUnset:
		return tangine.LevelUnset, nil
	case ast.LevelFail:
		return tangine.LevelFail, nil
	case ast.LevelReview:
		return tangine.LevelReview, nil
	default:
		return 0, fmt.Errorf("tangeul/codebook: unknown ast.Level %d", int(l))
	}
}
