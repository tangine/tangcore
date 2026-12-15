//ff:func feature=tango type=parser control=sequence
//ff:what parseCheckingClause — parse the CASE_REF of a "checking" clause
package parser

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// parseCheckingClause parses the CASE_REF following "checking": either a
// qualified `alias`.`case` reference or a bare local `case` reference.
// It reuses parseRef (the same grammar as FUNC_REF) since CASE_REF and
// FUNC_REF are structurally identical.
func parseCheckingClause(s string, path string, at textAt) (ast.Ref, string, error) {
	ref, rest, ok := parseRefAt(s, at)
	if !ok {
		return ast.Ref{}, "", errAt(path, at.line, diag.CodeSyntax, "expected backtick-quoted case name after 'checking'")
	}
	return ref, rest, nil
}
