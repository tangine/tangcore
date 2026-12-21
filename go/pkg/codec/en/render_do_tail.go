//ff:func feature=tangdown type=parser control=sequence
//ff:what renderDoTail — render a do edge's ' with {…}' and ' into {…}' clauses
package en

import "github.com/tangine/tangcore/go/pkg/ast"

// renderDoTail renders the clauses between a do edge's once and its condition:
// renderDoWith's " with {…}" then renderDoInto's " into {name: ctx[…], …}". It
// returns "" for a do edge with neither.
func renderDoTail(e ast.Exec) (string, error) {
	s, err := renderDoWith(e.Args)
	if err != nil {
		return "", err
	}
	into, err := renderDoInto(e.Outputs)
	if err != nil {
		return "", err
	}
	return s + into, nil
}
