//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what renderDoOutputsKo — render a do output block '{이름: 맥락["k"], …}'
package ko

import (
	"fmt"
	"strings"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// renderDoOutputsKo renders a do statement's outputs as '{name: 맥락["k"], …}'
// in source order (renderCtxRefKo). An entry without a name, or whose key has
// no surface form, is an error. It inverts parseDoOutputBlockKo.
func renderDoOutputsKo(outs []ast.DoOutput) (string, error) {
	parts := make([]string, 0, len(outs))
	for _, o := range outs {
		if o.Name == "" {
			return "", fmt.Errorf("ko: do output %q has no name, which the KO form requires", o.Key)
		}
		ref, err := renderCtxRefKo(o.Key, o.Sub)
		if err != nil {
			return "", err
		}
		parts = append(parts, o.Name+": "+ref)
	}
	return "{" + strings.Join(parts, ", ") + "}", nil
}
