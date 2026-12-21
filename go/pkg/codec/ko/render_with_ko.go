//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what renderWithKo — render the '`a` 그리고 `b` [그리고 {…}] 을 기준으로 하는' adnominal With modifier
package ko

import "github.com/tangine/tangcore/go/pkg/ast"

// renderWithKo renders a node's or host rule's 기준 modifier: the backtick terms
// chained by 그리고, then — when there are rule arguments — the {…} block
// (renderDoArgsKo) as the last term, then the object particle (받침-selected by
// the last term's name, 을 after a block) and '기준으로 하는'
// (parseWithModifierKo's inverse; canonical order: terms first, then the
// block). No terms and no arguments render to the empty string; an argument
// without a surface form is an error.
func renderWithKo(with []string, args []ast.DoArg) (string, error) {
	var parts []string
	for _, t := range with {
		parts = append(parts, "`"+t+"`")
	}
	particle := "을"
	if len(with) > 0 {
		particle = josaFor(with[len(with)-1], "을", "를")
	}
	if len(args) > 0 {
		block, err := renderDoArgsKo(args)
		if err != nil {
			return "", err
		}
		parts, particle = append(parts, block), "을"
	}
	if len(parts) == 0 {
		return "", nil
	}
	s := parts[0]
	for _, p := range parts[1:] {
		s += " 그리고 " + p
	}
	return s + " " + particle + " 기준으로 하는", nil
}
