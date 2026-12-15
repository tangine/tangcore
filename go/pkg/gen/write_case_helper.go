//ff:func feature=tango type=codegen control=sequence
//ff:what writeCaseHelper — writes the shared tangoCaseVerdict helper
package gen

import "strings"

// writeCaseHelper writes the shared tangoCaseVerdict helper: it Evaluates a
// case graph and folds its general-rule (warrant) results into one verdict —
// the maximum Verdict, or −1 when there are no results — returning the
// results and any Evaluate error alongside. The case rule funcs
// (renderCheckingWrapper), the endpoint/internal do bodies (writeCaseJudgment)
// and the Internal "every ... until" check all judge a case through it.
func writeCaseHelper(w *strings.Builder, trace bool) {
	// Register graph pointers in init functions: a graph builder can itself
	// reference a checking wrapper, so a map literal can form an init cycle.
	if trace {
		w.WriteString("var tangoTracedCases = make(map[*toulmin.Graph]bool)\n\n")
	}
	w.WriteString(`func tangoCaseVerdict(g *toulmin.Graph, ctx toulmin.Context) (float64, []toulmin.EvalResult, error) {
	results, err := g.Evaluate(ctx`)
	if trace {
		w.WriteString(", toulmin.EvalOption{Trace: tangoTracedCases[g]}")
	}
	w.WriteString(`)
	if err != nil {
		return 0, nil, err
	}
	v := -1.0
	for _, r := range results {
		if r.Verdict > v {
			v = r.Verdict
		}
	}
	return v, results, nil
}

// A host can explicitly collect errors from independent child cases.
// Without a package-local handler the engine propagates the failure.
type tangoCaseErrorKey struct{}

`)
}
