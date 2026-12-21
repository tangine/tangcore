//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what renderDoArgsKo — render an argument object '{name: value, …}' (a do/rule argument block or a nested object)
package ko

import (
	"fmt"
	"strings"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// renderDoArgsKo renders named arguments as '{name: value, …}' in source order,
// each value by renderDoArgValueKo; no fields render as '{}' (the callers never
// render an empty top-level block). A field without a name has no surface form
// and is an error. It inverts parseArgObjectKo.
func renderDoArgsKo(args []ast.DoArg) (string, error) {
	parts := make([]string, 0, len(args))
	for _, a := range args {
		if a.Name == "" {
			return "", fmt.Errorf("ko: an object field has no name")
		}
		v, err := renderDoArgValueKo(a)
		if err != nil {
			return "", err
		}
		parts = append(parts, a.Name+": "+v)
	}
	return "{" + strings.Join(parts, ", ") + "}", nil
}
