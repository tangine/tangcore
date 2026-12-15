//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what parseWithClause — parse "with_arg [and with_arg]*" (definitions terms and at most one {…} rule argument block)
package parser

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// parseWithClause parses a "with `term1` and {name: value, …} and `term2` ..."
// clause (parseWithTerm per term): the referenced Definitions term names in
// source order, and the arguments of the one optional {…} rule argument block,
// which may stand at any position among the terms.
func parseWithClause(s string, path string, at textAt) ([]string, []ast.DoArg, string, error) {
	var terms []string
	var args []ast.DoArg
	rest := s
	for {
		name, a, tail, err := parseWithTerm(rest, args != nil, path, at)
		if err != nil {
			return nil, nil, "", err
		}
		if a != nil {
			args = a
		} else {
			terms = append(terms, name)
		}
		rest = tail
		if r2, ok := takeKeyword(strings.TrimSpace(rest), "and"); ok {
			rest = r2
			continue
		}
		break
	}
	return terms, args, rest, nil
}
