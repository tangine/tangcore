//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what doSpecsExpr — the tangine.Backing argument of a do call (nil without arguments/outputs)
package gen

import (
	"strconv"
	"strings"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// doSpecsExpr renders the backing a do statement passes to its host function:
// nil when it has neither arguments nor outputs, else a tangine.Backing literal
// with one tangine.InSpec per argument in source order (doInSpecExpr — ctx
// references at any depth are tangine.CtxRef values the host function's
// Backing.Get/Arg/OptArg resolve when it reads the input) followed by one
// tangine.OutSpec per output in source order, naming the output and its ctx
// path.
func doSpecsExpr(e ast.Exec) string {
	if len(e.Args) == 0 && len(e.Outputs) == 0 {
		return "nil"
	}
	parts := make([]string, 0, len(e.Args)+len(e.Outputs))
	for _, a := range e.Args {
		parts = append(parts, doInSpecExpr(a))
	}
	for _, o := range e.Outputs {
		parts = append(parts, "tangine.OutSpec{Name: "+strconv.Quote(o.Name)+", Path: "+doSpecPath(o.Key, o.Sub)+"}")
	}
	return "tangine.Backing{" + strings.Join(parts, ", ") + "}"
}
