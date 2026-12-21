//ff:type feature=tangdown type=codegen
//ff:what bodyStep — one step of a provides/internal body in written order: an is-required check or a do statement
package gen

import "github.com/tangine/tangcore/go/pkg/ast"

// bodyStep is one step of a provides or internal body, in the order the
// document writes it (orderBodySteps): exactly one of Require and Exec is set.
// DoIdx is the 0-based index of Exec among the body's do statements — the n of
// its once key (onceKey).
type bodyStep struct {
	Line    int
	Require *ast.Require
	Exec    *ast.Exec
	DoIdx   int
}
