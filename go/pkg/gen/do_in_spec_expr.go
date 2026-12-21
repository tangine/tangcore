//ff:func feature=tangdown type=codegen control=sequence
//ff:what doInSpecExpr — the tangine.InSpec literal of one argument: its value (ctx references as tangine.CtxRef at any depth)
package gen

import (
	"strconv"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// doInSpecExpr renders one do or rule argument as a tangine.InSpec literal
// whose Value is argValueExpr(a): a top-level ctx reference and one nested in
// an object or array alike are tangine.CtxRef values, resolved by tangine
// against the current Context when the input is read (Backing.Get, Arg,
// OptArg) — a missing reference reads as nil.
func doInSpecExpr(a ast.DoArg) string {
	return "tangine.InSpec{Name: " + strconv.Quote(a.Name) + ", Value: " + argValueExpr(a) + "}"
}
