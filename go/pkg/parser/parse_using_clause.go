//ff:func feature=tango type=parser control=sequence
//ff:what parseUsingClause — parse "FUNC_REF [with_clause] [qual_clause] [grounded_clause]"
package parser

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// parseUsingClause parses the function reference following "using"/"uses",
// plus its optional "with" (definitions terms and rule arguments,
// parseWithClause), "qualified" and "grounded" clauses.
func parseUsingClause(s string, path string, at textAt) (ast.Ref, []string, []ast.DoArg, *float64, []string, string, error) {
	ref, rest, ok := parseRefAt(s, at)
	if !ok {
		return ast.Ref{}, nil, nil, nil, nil, "", errAt(path, at.line, diag.CodeSyntax, "expected function reference after 'using'")
	}
	var with []string
	var args []ast.DoArg
	rest = strings.TrimSpace(rest)
	if r2, ok2 := takeKeyword(rest, "with"); ok2 {
		terms, a, tail, err := parseWithClause(r2, path, at)
		if err != nil {
			return ast.Ref{}, nil, nil, nil, nil, "", err
		}
		with, args, rest = terms, a, tail
	}
	var qual *float64
	rest = strings.TrimSpace(rest)
	if r3, ok3 := takeKeyword(rest, "qualified"); ok3 {
		q, tail, err := parseQualifiedClause(r3, path, at.line)
		if err != nil {
			return ast.Ref{}, nil, nil, nil, nil, "", err
		}
		qual, rest = &q, tail
	}
	var grounds []string
	rest = strings.TrimSpace(rest)
	if r4, ok4 := takeKeyword(rest, "grounded"); ok4 {
		g, tail, err := parseGroundedClause(r4, path, at.line)
		if err != nil {
			return ast.Ref{}, nil, nil, nil, nil, "", err
		}
		grounds, rest = g, tail
	}
	return ref, with, args, qual, grounds, rest, nil
}
