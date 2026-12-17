//ff:func feature=tango type=codegen control=sequence
//ff:what writeCaseHelper — writes the shared tangoCaseVerdict helper
package gen

import "strings"

// writeCaseHelper delegates the case verdict and evidence to the engine.
func writeCaseHelper(w *strings.Builder, trace bool, cyclic ...bool) {
	cycles := len(cyclic) > 0 && cyclic[0]
	if cycles {
		w.WriteString("var tangoCaseMethods = make(map[*toulmin.Graph]toulmin.EvalMethod)\n\n")
	}
	// Register graph pointers in init functions: a graph builder can itself
	// reference a checking wrapper, so a map literal can form an init cycle.
	if trace {
		w.WriteString("var tangoTracedCases = make(map[*toulmin.Graph]bool)\n\n")
	}
	w.WriteString(`func tangoCaseVerdict(g *toulmin.Graph, ctx toulmin.Context) (float64, any, error) {
	return g.Evaluate(ctx`)
	if trace || cycles {
		w.WriteString(", toulmin.EvalOption{")
		if trace {
			w.WriteString("Trace: tangoTracedCases[g],")
		}
		if cycles {
			w.WriteString("Method: tangoCaseMethods[g],")
		}
		w.WriteString("}")
	}
	w.WriteString(`)
}

// A host can explicitly collect errors from independent child cases.
// Without a package-local handler the engine propagates the failure.
type tangoCaseErrorKey struct{}

`)
}
