//ff:func feature=tangdown type=util control=selection
//ff:what RoleFromAST — map an ast.Role to its 2-bit RoleCode, erroring on unknown
package codebook

import (
	"fmt"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// RoleFromAST maps an ast.Role to its codebook RoleCode (§2.2). An unrecognized
// Role is a hard error — never a silent fallback.
func RoleFromAST(r ast.Role) (tangine.RoleCode, error) {
	switch r {
	case ast.GeneralRule:
		return tangine.RoleGeneral, nil
	case ast.CounterRule:
		return tangine.RoleCounter, nil
	case ast.ExceptRule:
		return tangine.RoleExcept, nil
	default:
		return 0, fmt.Errorf("tangeul/codebook: unknown ast.Role %d", int(r))
	}
}
