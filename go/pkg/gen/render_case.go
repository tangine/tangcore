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
	if c.Retention != nil || c.AllowCycles != nil || c.Alpha != 0 || c.N != 0 || c.AlphaRef != nil || c.NRef != nil {
		fmt.Fprintf(w, "func init() { tangoCaseOptions[%s] = toulmin.EvalOption{", varName)
		if c.AllowCycles != nil {
			w.WriteString("Method:toulmin.Recursive,")
		}
		if c.Retention != nil {
			fmt.Fprintf(w, "Retention:%g,", *c.Retention)
		}
		if c.Alpha != 0 {
			fmt.Fprintf(w, "Alpha:%g,", c.Alpha)
		}
		if c.N != 0 {
			fmt.Fprintf(w, "N:%g,", c.N)
		}
		w.WriteString("} }\n")
	}
	if c.AlphaRef != nil || c.NRef != nil {
		fmt.Fprintf(w, "func init(){ tangoCaseInputs[%s] = []toulmin.InSpec{", varName)
		for i, ref := range []*ast.DoArg{c.AlphaRef, c.NRef} {
			if ref != nil {
				fmt.Fprintf(w, "{Name:%q,Path:%s},", []string{"Alpha", "N"}[i], doSpecPath(ref.Value, ref.Sub))
			}
		}
		w.WriteString("} }\n")
	}
	if caseHasLevel(c) {
		fmt.Fprintf(w, "func init() { tangoTracedCases[%s] = true }\n", varName)
	}
	fmt.Fprintln(w)
	return nil
}
