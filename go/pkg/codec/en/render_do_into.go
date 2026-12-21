//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what renderDoInto — render a do edge's ' into {name: ctx["key"], …}' output clause
package en

import (
	"fmt"
	"strings"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// renderDoInto renders the do outputs as " into {name: ctx["key"]["sub"], …}"
// in source order (each path by renderCtxRef), and "" when there are none. An
// output without a name, or whose key has no surface form, is an error. It
// inverts parser.parseDoInto.
func renderDoInto(outs []ast.DoOutput) (string, error) {
	if len(outs) == 0 {
		return "", nil
	}
	parts := make([]string, 0, len(outs))
	for _, o := range outs {
		if o.Name == "" {
			return "", fmt.Errorf("en: do output %q has no name, which the into {name: ctx[…]} form requires", o.Key)
		}
		ref, err := renderCtxRef(o.Key, o.Sub)
		if err != nil {
			return "", err
		}
		parts = append(parts, o.Name+": "+ref)
	}
	return " into {" + strings.Join(parts, ", ") + "}", nil
}
