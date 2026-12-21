//ff:func feature=tangdown type=codegen control=selection
//ff:what levelArg — maps a Node's Level to its tangine.Level codegen argument
package gen

import "github.com/tangine/tangcore/go/pkg/ast"

// levelArg maps a Node's Level to the tangine.Level identifier it codegens
// to: fail maps to tangine.Fail, review maps to tangine.Review. LevelUnset
// returns "" — the caller filters it out before emitting a .Level(...) call.
func levelArg(l ast.Level) string {
	switch l {
	case ast.LevelFail:
		return "tangine.Fail"
	case ast.LevelReview:
		return "tangine.Review"
	default:
		return ""
	}
}
