//ff:func feature=tango type=codegen control=iteration dimension=2
//ff:what renderSystem — run synchronous ticks with a bounded stop policy
package gen

import (
	"fmt"
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"strings"
)

func renderSystem(w *strings.Builder, subject string, s ast.System) {
	fmt.Fprintf(w, "func tangoSystem_%s_%s(ctx toulmin.Context) error {\n", goIdent(subject), goIdent(s.Name))
	for i, list := range [][]string{s.Cases, s.Stops} {
		fmt.Fprintf(w, "group%d:=[]*toulmin.Graph{", i)
		for _, name := range list {
			fmt.Fprintf(w, "%sGraph,", goIdent(name))
		}
		fmt.Fprintln(w, "}")
	}
	fmt.Fprintln(w, "graphs:=map[string]*toulmin.Graph{")
	for _, list := range [][]string{s.Cases, s.Stops} {
		for _, name := range list {
			fmt.Fprintf(w, "%q:%sGraph,\n", name, goIdent(name))
		}
	}
	fmt.Fprintln(w, "}")
	fmt.Fprintf(w, "for range %d {\n", s.MaxTicks)
	w.WriteString(`if err:=toulmin.GoContext(ctx).Err();err!=nil{return err}
 options:=make(map[string]toulmin.EvalOption,len(graphs))
 for name,g:=range graphs{
 opt,err:=tangoTickOption(g,ctx)
 if err!=nil{return err}
 options[name]=opt
 }
 stops,err:=toulmin.Tick(ctx,group0,group1,options)
 if err!=nil{return err}
 for _,stop:=range stops{if stop.Verdict>0{return nil}}
 }
 return nil
 }
 `)
}
