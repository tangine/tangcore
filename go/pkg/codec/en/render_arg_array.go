//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what renderArgArray — render argument elements as a json-like array '[value, …]'
package en

import (
	"fmt"
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// renderArgArray renders elements as "[value, …]" in source order, each by
// renderDoArgValue, and "[]" when there are none. An element carrying a name
// has no surface form (an array element is unnamed) and is an error. It
// inverts parser.parseArgArray.
func renderArgArray(elems []ast.DoArg) (string, error) {
	parts := make([]string, 0, len(elems))
	for _, a := range elems {
		if a.Name != "" {
			return "", fmt.Errorf("en: array element carries a name %q, which an array has no surface form for", a.Name)
		}
		v, err := renderDoArgValue(a)
		if err != nil {
			return "", err
		}
		parts = append(parts, v)
	}
	return "[" + strings.Join(parts, ", ") + "]", nil
}
