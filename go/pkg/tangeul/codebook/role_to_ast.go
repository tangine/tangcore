//ff:func feature=tangdown type=util control=selection
//ff:what RoleToAST — map a RoleCode back to its ast.Role, erroring on unknown
package codebook

import (
	"fmt"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// RoleToAST maps a codebook RoleCode back to its ast.Role (§2.2), the inverse
// of RoleFromAST. An unrecognized code is a hard error — never a silent
// fallback.
func RoleToAST(c tangine.RoleCode) (ast.Role, error) {
	switch c {
	case tangine.RoleGeneral:
		return ast.GeneralRule, nil
	case tangine.RoleCounter:
		return ast.CounterRule, nil
	case tangine.RoleExcept:
		return ast.ExceptRule, nil
	default:
		return 0, fmt.Errorf("tangeul/codebook: unknown tangine.RoleCode %d", uint16(c))
	}
}
