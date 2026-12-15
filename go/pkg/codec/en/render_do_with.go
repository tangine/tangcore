//ff:func feature=tango type=parser control=sequence
//ff:what renderDoWith — render a do edge's ' with {name: value, …}' clause
package en

import "github.com/toulminhq/tangocore/go/pkg/ast"

// renderDoWith renders the do arguments as " with {name: value, …}" in source
// order (renderArgObject, values may nest), and "" when there are none. It
// inverts parser.parseDoWith.
func renderDoWith(args []ast.DoArg) (string, error) {
	if len(args) == 0 {
		return "", nil
	}
	obj, err := renderArgObject(args)
	if err != nil {
		return "", err
	}
	return " with " + obj, nil
}
