//ff:func feature=tangdown type=codegen control=sequence
//ff:what writeCaseHelper — writes the shared tangdownCaseVerdict helper
package gen

import "strings"

// writeCaseHelper delegates the case verdict and evidence to the engine.
func writeCaseHelper(w *strings.Builder, trace bool, configured ...bool) {
	options := len(configured) > 0 && configured[0]
	dynamic := len(configured) > 1 && configured[1]
	if dynamic {
		w.WriteString("var tangdownCaseInputs = make(map[*tangine.Graph][]tangine.InSpec)\n\n")
	}
	if options {
		w.WriteString("var tangdownCaseOptions = make(map[*tangine.Graph]tangine.EvalOption)\n\n")
	}
	// Register graph pointers in init functions: a graph builder can itself
	// reference a checking wrapper, so a map literal can form an init cycle.
	if trace {
		w.WriteString("var tangdownTracedCases = make(map[*tangine.Graph]bool)\n\n")
	}
	systems := len(configured) > 2 && configured[2]
	if systems {
		w.WriteString(`func tangdownTickOption(g *tangine.Graph, ctx tangine.Context) (tangine.EvalOption,error) {
`)
	} else {
		w.WriteString(`func tangdownCaseVerdict(g *tangine.Graph, ctx tangine.Context) (float64, any, error) {
`)
	}
	if options {
		w.WriteString("\topt := tangdownCaseOptions[g]\n")
	} else if systems {
		w.WriteString("var opt tangine.EvalOption\n")
	}
	if dynamic {
		failure := "0,nil,"
		if systems {
			failure = "opt,"
		}
		w.WriteString(`for _, input := range tangdownCaseInputs[g] {
 value, err := tangine.Arg[any](ctx, tangine.Backing{input}, input.Name)
 if err!=nil {return ` + failure + `err}
 var n float64
 switch x:=value.(type) {
 case float64: n=x
 case float32: n=float64(x)
 case int: n=float64(x)
 case int64: n=float64(x)
 case int32: n=float64(x)
 }
 if !(n>0 && n<=1.7976931348623157e308) {return ` + failure + `tangdownFmt.Errorf("tangdown: %s from %v must be a finite positive number",input.Name,input.Path)}
 if input.Name=="Alpha" {opt.Alpha=n} else {opt.N=n}
}
`)
	}
	if trace && (systems || options) {
		w.WriteString("\topt.Trace = tangdownTracedCases[g]\n")
	}
	if systems {
		w.WriteString(`return opt,nil
}
func tangdownCaseVerdict(g *tangine.Graph,ctx tangine.Context)(float64,any,error){
 opt,err:=tangdownTickOption(g,ctx)
 if err!=nil{return 0,nil,err}
`)
	}
	w.WriteString("\treturn g.Evaluate(ctx")
	if systems || options {
		w.WriteString(", opt")
	} else if trace {
		w.WriteString(", tangine.EvalOption{Trace: tangdownTracedCases[g],}")
	}
	w.WriteString(`)
}

// A host can explicitly collect errors from independent child cases.
// Without a package-local handler the engine propagates the failure.
type tangdownCaseErrorKey struct{}

`)
}
