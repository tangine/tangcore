//ff:func feature=tango type=codegen control=sequence
//ff:what writeCaseHelper — writes the shared tangoCaseVerdict helper
package gen

import "strings"

// writeCaseHelper delegates the case verdict and evidence to the engine.
func writeCaseHelper(w *strings.Builder, trace bool, configured ...bool) {
	options := len(configured) > 0 && configured[0]
	if options {
		w.WriteString("var tangoCaseOptions = make(map[*toulmin.Graph]toulmin.EvalOption)\n\n")
	}
	// Register graph pointers in init functions: a graph builder can itself
	// reference a checking wrapper, so a map literal can form an init cycle.
	if trace {
		w.WriteString("var tangoTracedCases = make(map[*toulmin.Graph]bool)\n\n")
	}
	w.WriteString(`func tangoCaseVerdict(g *toulmin.Graph, ctx toulmin.Context) (float64, any, error) {
`)
	if options {
		w.WriteString("\topt := tangoCaseOptions[g]\n")
		if trace {
			w.WriteString("\topt.Trace = tangoTracedCases[g]\n")
		}
		w.WriteString("\treturn g.Evaluate(ctx, opt")
	} else {
		w.WriteString("\treturn g.Evaluate(ctx")
		if trace {
			w.WriteString(", toulmin.EvalOption{Trace: tangoTracedCases[g],}")
		}
	}
	w.WriteString(`)
}

// A host can explicitly collect errors from independent child cases.
// Without a package-local handler the engine propagates the failure.
type tangoCaseErrorKey struct{}

`)
}
