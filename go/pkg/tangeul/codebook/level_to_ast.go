//ff:func feature=tangdown type=util control=selection
//ff:what LevelToAST — map a LevelCode back to its ast.Level, erroring on unknown
package codebook

import (
	"fmt"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// LevelToAST maps a codebook LevelCode back to its ast.Level (§5.5), the inverse
// of LevelFromAST. It preserves LevelUnset verbatim (no default injection). An
// unrecognized code is a hard error — never a silent fallback.
func LevelToAST(c tangine.LevelCode) (ast.Level, error) {
	switch c {
	case tangine.LevelUnset:
		return ast.LevelUnset, nil
	case tangine.LevelFail:
		return ast.LevelFail, nil
	case tangine.LevelReview:
		return ast.LevelReview, nil
	default:
		return 0, fmt.Errorf("tangeul/codebook: unknown tangine.LevelCode %d", uint16(c))
	}
}
