//ff:func feature=tango type=codegen control=iteration dimension=1
//ff:what doSpecsExpr — the toulmin.Backing argument of a do call (nil without arguments/outputs)
package gen

import (
	"strconv"
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// doSpecsExpr renders the backing a do statement passes to its host function:
// nil when it has neither arguments nor outputs, else a toulmin.Backing literal
// with one toulmin.InSpec per argument in source order (doInSpecExpr — ctx
// references at any depth are toulmin.CtxRef values the host function's
// Backing.Get/Arg/OptArg resolve when it reads the input) followed by one
// toulmin.OutSpec per output in source order, naming the output and its ctx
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
		parts = append(parts, "toulmin.OutSpec{Name: "+strconv.Quote(o.Name)+", Path: "+doSpecPath(o.Key, o.Sub)+"}")
	}
	return "toulmin.Backing{" + strings.Join(parts, ", ") + "}"
}
