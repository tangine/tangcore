//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what renderWith — render a rule's with clause: definitions terms `t` and `u`, then the {…} rule argument block
package en

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// renderWith renders a node's or host rule's with clause: the first part
// follows "with", each later part follows "and" (parseWithClause's inverse).
// The canonical order is the definitions terms first, then the {…} rule
// argument block (renderArgObject) when there are args. Nothing to render
// gives the empty string; an argument without a surface form is an error.
func renderWith(with []string, args []ast.DoArg) (string, error) {
	parts := make([]string, 0, len(with)+1)
	for _, t := range with {
		parts = append(parts, "`"+t+"`")
	}
	if len(args) > 0 {
		obj, err := renderArgObject(args)
		if err != nil {
			return "", err
		}
		parts = append(parts, obj)
	}
	if len(parts) == 0 {
		return "", nil
	}
	return " with " + strings.Join(parts, " and "), nil
}
