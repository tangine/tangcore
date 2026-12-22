//ff:func feature=tangdown type=codegen control=iteration dimension=2
//ff:what renderSystem — run synchronous ticks with a bounded stop policy
package gen

import (
	"fmt"
	"github.com/tangine/tangcore/go/pkg/ast"
	"strings"
)

func renderSystem(w *strings.Builder, subject string, s ast.System) {
	fmt.Fprintf(w, "// Tangdown system %q\nfunc System%s(ctx tangine.Context) error { return tangdownSystem_%s_%s(ctx) }\n", s.Name, goIdentExported(s.Name), goIdent(subject), goIdent(s.Name))
	fmt.Fprintf(w, "func tangdownSystem_%s_%s(ctx tangine.Context) error {\n", goIdent(subject), goIdent(s.Name))
	for i, list := range [][]string{s.Cases, s.Stops} {
		fmt.Fprintf(w, "group%d:=[]*tangine.Graph{", i)
		for _, name := range list {
			fmt.Fprintf(w, "%sGraph,", goIdent(name))
		}
		fmt.Fprintln(w, "}")
	}
	fmt.Fprintln(w, "graphs:=map[string]*tangine.Graph{")
	for _, list := range [][]string{s.Cases, s.Stops} {
		for _, name := range list {
			fmt.Fprintf(w, "%q:%sGraph,\n", name, goIdent(name))
		}
	}
	fmt.Fprintln(w, "}")
	fmt.Fprintf(w, "for range %d {\n", s.MaxTicks)
	w.WriteString(`if err:=tangine.GoContext(ctx).Err();err!=nil{return err}
 `)
	renderTickPhase(w, subject, s.Name+"/observe", s.Observations)
	fmt.Fprintln(w, "options:=make(map[string]tangine.EvalOption,len(graphs))")
	if len(s.Actions) == 0 {
		w.WriteString(`for name,g:=range graphs{
 opt,err:=tangdownTickOption(g,ctx)
 if err!=nil{return err}
 options[name]=opt
 }
 stops,err:=tangine.Tick(ctx,group0,group1,options)
 `)
	} else {
		renderTickOptions(w, s.Cases)
		fmt.Fprintln(w, "stops,err:=tangine.TickWithAction(ctx,group0,group1,options,func(ctx tangine.Context)error{")
		renderTickPhase(w, subject, s.Name+"/act", s.Actions)
		renderTickOptions(w, s.Stops)
		fmt.Fprintln(w, "return nil })")
	}
	fmt.Fprintln(w, "if err!=nil{return err}")
	w.WriteString(` for _,stop:=range stops{if stop.Verdict>0{return nil}}
 }
 return nil
 }
 `)
}

// Gate actions on a snapshot, without evaluating their condition a second time.
func renderTickPhase(w *strings.Builder, subject, owner string, steps []ast.Exec) {
	if len(steps) == 0 {
		return
	}
	fmt.Fprintln(w, "{")
	vars := map[string]string{}
	for i, e := range steps {
		if e.Node == "" || vars[e.Node] != "" {
			continue
		}
		if len(vars) == 0 {
			fmt.Fprintln(w, `raw,_:=ctx.Get("judgments"); judgments,_:=raw.(map[string]any)`)
		}
		v := fmt.Sprintf("verdict%d", i)
		fmt.Fprintf(w, "record%d,_:=judgments[%q].(map[string]any); %s,_:=record%d[%q].(float64)\n", i, e.Node, v, i, "verdict")
		vars[e.Node] = v
	}
	for i, e := range steps {
		writeDoStep(w, e, vars[e.Node], onceKey(subject, "system/"+owner, i))
	}
	fmt.Fprintln(w, "}")
}

// Resolve dynamic stop options only after the action has produced its outputs.
func renderTickOptions(w *strings.Builder, names []string) {
	for _, name := range names {
		fmt.Fprintf(w, "{ opt,err:=tangdownTickOption(graphs[%q],ctx);if err!=nil{return err};options[%q]=opt }\n", name, name)
	}
}
