//ff:func feature=tangdown type=codegen control=sequence
//ff:what writeDoStep — writes one do statement of a do func: condition, once guard, call, error return
package gen

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// writeDoStep writes one do statement of a do func: wrapped in its condition
// (doCondExpr on the case verdict variable v; none for an unconditional do),
// optionally in a tangdown.OnceDone/OnceMark guard on key that is consumed only
// after the call succeeds, calling the function as fn(ctx, specs) (doCallExpr)
// and returning its error immediately — a failing do stops the execution.
func writeDoStep(w *strings.Builder, e ast.Exec, v, key string) {
	call := doCallExpr(e, "ctx")
	cond := doCondExpr(v, e)
	indent := "\t"
	if cond != "" {
		fmt.Fprintf(w, "%sif %s {\n", indent, cond)
		indent += "\t"
	}
	if e.Once {
		fmt.Fprintf(w, "%sif !tangdown.OnceDone(ctx, %s) {\n", indent, strconv.Quote(key))
		fmt.Fprintf(w, "%s\tif err := %s; err != nil {\n", indent, call)
		fmt.Fprintf(w, "%s\t\treturn err\n", indent)
		fmt.Fprintf(w, "%s\t}\n", indent)
		fmt.Fprintf(w, "%s\ttangdown.OnceMark(ctx, %s)\n", indent, strconv.Quote(key))
		fmt.Fprintf(w, "%s}\n", indent)
	} else {
		fmt.Fprintf(w, "%sif err := %s; err != nil {\n", indent, call)
		fmt.Fprintf(w, "%s\treturn err\n", indent)
		fmt.Fprintf(w, "%s}\n", indent)
	}
	if cond != "" {
		fmt.Fprintln(w, "\t}")
	}
}
