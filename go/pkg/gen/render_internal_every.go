//ff:func feature=tangdown type=codegen control=sequence
//ff:what renderInternalEvery — writes an unexported ticker-driven runner executing its do statements once per tick
package gen

import (
	"fmt"
	"strings"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// renderInternalEvery writes an unexported ticker-driven runner for an
// "every <interval> [until <case>]" trigger. Its do statements form a local
// do func `tick` (writeDoBody, once keys owned by the runner's function name)
// executed once per tick (each tick is one execution with its own case
// verdicts), sharing ctx across the whole loop (the "once" guard's lifetime). Before each tick the "until" case (if any) is judged and
// a verdict > 0 ends the loop; a failed until judgment does not end it. A do
// error ends that tick only — Internal has no caller to report it to. An
// interval normalizeInterval cannot turn into a positive duration (e.g. the
// clock schedule "7:00") is an error and nothing is written.
func renderInternalEvery(w *strings.Builder, subject string, in ast.Internal, idx int) error {
	d, err := normalizeInterval(in.Interval)
	if err != nil {
		return fmt.Errorf("gen: internal line %d: %w", in.Line, err)
	}
	fnName := tickFuncName(subject, in, idx)
	fmt.Fprintf(w, "func %s(ctx tangine.Context) {\n", fnName)
	fmt.Fprintln(w, "\ttick := func(ctx tangine.Context, backing tangine.Backing) error {")
	writeDoBody(w, subject, fnName, orderBodySteps(nil, in.Execs))
	fmt.Fprintln(w, "\t}")
	fmt.Fprintf(w, "\tticker := time.NewTicker(time.Duration(%d)) // interval: %q\n", int64(d), in.Interval)
	fmt.Fprintln(w, "\tdefer ticker.Stop()")
	fmt.Fprintln(w, "\tfor range ticker.C {")
	if in.Until != "" {
		fmt.Fprintf(w, "\t\tif v, _, err := tangdownCaseVerdict(%sGraph, ctx); err == nil && v > 0 {\n", goIdent(in.Until))
		fmt.Fprintln(w, "\t\t\treturn")
		fmt.Fprintln(w, "\t\t}")
	}
	fmt.Fprintln(w, "\t\t_ = tick(ctx, nil) // a do error ends this tick only")
	fmt.Fprintln(w, "\t}")
	fmt.Fprintln(w, "}")
	fmt.Fprintln(w)
	return nil
}
