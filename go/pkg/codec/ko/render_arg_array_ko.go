//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what renderArgArrayKo — render an argument array '[value, …]'
package ko

import (
	"fmt"
	"strings"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// renderArgArrayKo renders array elements as '[value, …]' in source order,
// each by renderDoArgValueKo; no elements render as '[]'. An element carrying a
// name has no surface form and is an error. It inverts parseArgArrayKo.
func renderArgArrayKo(items []ast.DoArg) (string, error) {
	parts := make([]string, 0, len(items))
	for _, a := range items {
		if a.Name != "" {
			return "", fmt.Errorf("ko: array element %q carries a name", a.Name)
		}
		v, err := renderDoArgValueKo(a)
		if err != nil {
			return "", err
		}
		parts = append(parts, v)
	}
	return "[" + strings.Join(parts, ", ") + "]", nil
}
