//ff:func feature=tango type=codegen control=sequence
//ff:what writeCaseHelper — writes the shared tangoCaseVerdict helper
package gen

import "strings"

// writeCaseHelper delegates the case verdict and evidence to the engine.
func writeCaseHelper(w *strings.Builder, trace bool, configured ...bool) {
	options := len(configured) > 0 && configured[0]
	dynamic := len(configured) > 1 && configured[1]
	if dynamic {
		w.WriteString("var tangoCaseInputs = make(map[*toulmin.Graph][]toulmin.InSpec)\n\n")
	}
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
		if dynamic {
			w.WriteString(`for _, input := range tangoCaseInputs[g] {
 value, err := toulmin.Arg[any](ctx, toulmin.Backing{input}, input.Name)
 if err!=nil {return 0,nil,err}
 var n float64
 switch x:=value.(type) {
 case float64: n=x
 case float32: n=float64(x)
 case int: n=float64(x)
 case int64: n=float64(x)
 case int32: n=float64(x)
 }
 if !(n>0 && n<=1.7976931348623157e308) {return 0,nil,tangoFmt.Errorf("tango: %s from %v must be a finite positive number",input.Name,input.Path)}
 if input.Name=="Alpha" {opt.Alpha=n} else {opt.N=n}
}
`)
		}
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
