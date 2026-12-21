//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what renderStringListDef — emit a string-list definition as a tangine.NewStringListSpec var
package gen

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func renderStringListDef(w *strings.Builder, d ast.Definition, values []string) defInfo {
	ident := goIdent(d.Name) + "Spec"
	fmt.Fprintf(w, "var %s = tangine.NewStringListSpec(%s, []string{", ident, strconv.Quote(d.Name))
	for i, value := range values {
		if i > 0 {
			w.WriteString(", ")
		}
		w.WriteString(strconv.Quote(value))
	}
	fmt.Fprintln(w, "})")
	fmt.Fprintln(w)
	return defInfo{Spec: ident, Kind: d.Kind}
}
