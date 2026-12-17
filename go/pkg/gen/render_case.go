//ff:func feature=tango type=codegen control=sequence
//ff:what renderCase — writes one case's graph-builder function and package-level var
package gen

import (
	"fmt"
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// renderCase writes one case's graph-builder function — node
// registration, defeat edges and supersede edges, in that document order —
// followed by its package-level graph var. A case only judges: one carrying
// execution statements (an AST the parsers no longer produce; validate rejects
// it) is an error and nothing is written, and so is a node `{…}` rule argument
// gen cannot register (checkCaseRuleArgs).
func renderCase(w *strings.Builder, gc *genContext, c ast.Case) error {
	if len(c.Execs) > 0 {
		return fmt.Errorf("gen: case %q line %d: a case only judges; do/undo/run statements in a case are not generated", c.Name, c.Execs[0].Line)
	}
	if err := checkCaseRuleArgs(c); err != nil {
		return err
	}
	fnName := "new" + goIdentExported(c.Name) + "Graph"
	varName := goIdent(c.Name) + "Graph"
	writeCaseDoc(w, c)
	fmt.Fprintf(w, "func %s() *toulmin.Graph {\n", fnName)
	fmt.Fprintf(w, "\tg := toulmin.NewGraph(%s)\n", quoteGraphName(c.Name))
	nodes := registerCaseNodes(w, gc, c)
	registerCaseAttacks(w, c, nodes)
	registerCaseSupersedes(w, c, nodes)
	fmt.Fprintln(w)
	writeUnusedNodeGuards(w, c, nodes)
	fmt.Fprintln(w, "\treturn g")
	fmt.Fprintln(w, "}")
	fmt.Fprintln(w)
	fmt.Fprintf(w, "var %s = %s()\n", varName, fnName)
	if c.AllowCycles != nil {
		fmt.Fprintf(w, "func init() { tangoCaseMethods[%s] = toulmin.Recursive }\n", varName)
	}
	if caseHasLevel(c) {
		fmt.Fprintf(w, "func init() { tangoTracedCases[%s] = true }\n", varName)
	}
	fmt.Fprintln(w)
	return nil
}
