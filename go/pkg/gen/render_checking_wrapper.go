//ff:func feature=tango type=codegen control=sequence
//ff:what renderCheckingWrapper — writes a case's exported rule func (max verdict + results; errors propagate, never a silent -1)
package gen

import (
	"fmt"
	"strings"
)

// renderCheckingWrapper writes the case's rule func
// func(toulmin.Context, toulmin.Backing) (float64, any): it judges the target
// case's graph through tangoCaseVerdict and returns the case verdict (the
// maximum general-rule Verdict, −1 when there is none) and the
// []toulmin.EvalResult as evidence. Evaluate records the judgment. A failed
// Evaluate is not folded into −1 ("does not apply"): the rule signature has no
// error slot, so unless a host explicitly collects the failure, the rule func panics with the error and the engine's safeCall
// turns it into the calling graph's Evaluate/Run error (failure is never
// silent). Endpoint and internal bodies judge cases through tangoCaseVerdict
// directly and get the error as a value.
func renderCheckingWrapper(w *strings.Builder, fnName, targetCase string) {
	fmt.Fprintf(w, "func %s(ctx toulmin.Context, backing toulmin.Backing) (float64, any) {\n", fnName)
	fmt.Fprintf(w, "\tv, results, err := tangoCaseVerdict(%sGraph, ctx)\n", goIdent(targetCase))
	fmt.Fprintln(w, "\tif err != nil {")
	fmt.Fprintln(w, "\t\tcollect, _ := toulmin.GoContext(ctx).Value(tangoCaseErrorKey{}).(func(toulmin.Context, string, error) bool)")
	fmt.Fprintf(w, "\t\tif collect != nil && collect(ctx, %q, err) {\n", targetCase)
	fmt.Fprintln(w, "\t\t\treturn -1, err")
	fmt.Fprintln(w, "\t\t}")
	fmt.Fprintln(w, "\t\tpanic(err) // surfaced by the engine as this rule's Evaluate/Run error")
	fmt.Fprintln(w, "\t}")
	fmt.Fprintln(w, "\treturn v, results")
	fmt.Fprintln(w, "}")
	fmt.Fprintln(w)
}
