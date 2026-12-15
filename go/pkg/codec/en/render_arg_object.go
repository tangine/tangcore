//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what renderArgObject — render argument fields as a json-like object '{name: value, …}'
package en

import (
	"fmt"
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// renderArgObject renders fields as "{name: value, …}" in source order, each
// value by renderDoArgValue, and "{}" when there are none. A field without a
// name has no surface form and is an error. It inverts parser.parseArgObject.
func renderArgObject(fields []ast.DoArg) (string, error) {
	parts := make([]string, 0, len(fields))
	for _, a := range fields {
		if a.Name == "" {
			return "", fmt.Errorf("en: object field has no name (a %s value %q)", a.Kind, a.Value)
		}
		v, err := renderDoArgValue(a)
		if err != nil {
			return "", err
		}
		parts = append(parts, a.Name+": "+v)
	}
	return "{" + strings.Join(parts, ", ") + "}", nil
}
