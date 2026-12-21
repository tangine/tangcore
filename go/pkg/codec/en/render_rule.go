//ff:func feature=tangdown type=parser control=sequence
//ff:what renderRule — render a Rules host declaration (`` `n` uses <func> [with …] [grounded on …] ``)
package en

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// renderRule renders a tangdown:Rules entry, a host rule declaration. Its with
// clause (terms, then the {…} rule argument block) is rendered by renderWith,
// whose error it returns. A rule without a host function has no surface form
// (the expression rule was removed) and is an error.
func renderRule(r ast.InlineRule) (string, error) {
	if r.Using == nil {
		return "", fmt.Errorf("rule %q has no host function", r.Name)
	}
	s := "`" + r.Name + "` uses " + renderRef(*r.Using)
	with, err := renderWith(r.With, r.Args)
	if err != nil {
		return "", err
	}
	s += with
	if len(r.Grounds) > 0 {
		s += " grounded on " + renderBacktickNames(r.Grounds)
	}
	return s, nil
}
