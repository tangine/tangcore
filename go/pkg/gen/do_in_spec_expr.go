//ff:func feature=tango type=codegen control=sequence
//ff:what doInSpecExpr — the toulmin.InSpec literal of one argument: its value (ctx references as toulmin.CtxRef at any depth)
package gen

import (
	"strconv"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// doInSpecExpr renders one do or rule argument as a toulmin.InSpec literal
// whose Value is argValueExpr(a): a top-level ctx reference and one nested in
// an object or array alike are toulmin.CtxRef values, resolved by toulmin
// against the current Context when the input is read (Backing.Get, Arg,
// OptArg) — a missing reference reads as nil.
func doInSpecExpr(a ast.DoArg) string {
	return "toulmin.InSpec{Name: " + strconv.Quote(a.Name) + ", Value: " + argValueExpr(a) + "}"
}
