//ff:func feature=tangdown type=parser control=sequence
//ff:what renderInlineRuleKo — render a 규칙 host declaration ('`n` 은 … `별칭`.`함수` 쓰는 규칙이다')
package ko

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// renderInlineRuleKo renders a tangdown:규칙 entry, a host rule declaration: the
// name, the 기준 clause (terms, then the {…} rule argument block), the 근거
// clause, and the function. A rule without a host function has no surface form
// (the condition rule was removed) and is an error.
func renderInlineRuleKo(r ast.InlineRule) (string, error) {
	if r.Using == nil {
		return "", fmt.Errorf("rule %q has no host function", r.Name)
	}
	s := "`" + r.Name + "` " + josaFor(r.Name, "은", "는") + " "
	with, err := renderWithKo(r.With, r.Args)
	if err != nil {
		return "", err
	}
	if with != "" {
		s += with + " "
	}
	if len(r.Grounds) > 0 {
		s += renderGroundsKo(r.Grounds) + " "
	}
	return s + renderRefKo(*r.Using) + " 쓰는 규칙이다", nil
}
