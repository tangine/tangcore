//ff:func feature=tango type=parser control=selection
//ff:what renderDoCond — render a do statement's condition (' when `C` [gate]', ' unless `C`', or none)
package en

import (
	"fmt"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// renderDoCond renders the condition that ends a do statement: nothing for an
// unconditional do (empty Node), " unless `C`" for a negated one, or
// " when `C`" with its optional certainty clause; C is `alias`.`C` when
// NodeAlias is set. A gate on an unconditional or
// negated do has no surface form and is an error.
func renderDoCond(e ast.Exec) (string, error) {
	cond := renderRef(ast.Ref{Alias: e.NodeAlias, Name: e.Node})
	switch {
	case e.Certainty != nil && (e.Unless || e.Node == ""):
		return "", fmt.Errorf("en: do %s carries a certainty gate without a 'when' condition", renderRef(*e.Func))
	case e.Node == "" && e.Unless:
		return "", fmt.Errorf("en: do %s is negated but has no condition case", renderRef(*e.Func))
	case e.Node == "":
		return "", nil
	case e.Unless:
		return " unless " + cond, nil
	case e.Certainty != nil:
		return " when " + cond + " " + renderCertainty(*e.Certainty), nil
	default:
		return " when " + cond, nil
	}
}
