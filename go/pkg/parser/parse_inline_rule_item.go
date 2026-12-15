//ff:func feature=tango type=parser control=sequence
//ff:what parseInlineRuleItem — parse one Rules entry, a host rule declaration (`` `n` uses <func> … ``)
package parser

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// parseInlineRuleItem parses "`name` uses <func> [with …] [grounded on …]".
// A checking clause ("`name` checking `C`", "`name` uses checking `C`"), a
// weight (qualified) or a level belongs to a case binding (TGP-024, as KO).
// The removed expression rule form "`name` when <condition>" is rejected
// (TGP-020): an atomic judgment is a rule function, so a comparison is written
// as a host rule using an expression function.
func parseInlineRuleItem(it item, path string) (ast.InlineRule, error) {
	name, rest, nameSpan, ok := takeBacktickAt(it.Text, it.at())
	if !ok {
		return ast.InlineRule{}, errAt(path, it.Line, diag.CodeSyntax, "expected backtick-quoted rule name, got %q", it.Text)
	}
	if _, cond := takeKeyword(rest, "when"); cond {
		return ast.InlineRule{}, errAt(path, it.Line, diag.CodeRemovedForm, "the expression rule form '`name` when <condition>' was removed; declare a host rule: '`name` uses `expression`.`F` with {…}'")
	}
	using, host := takeKeyword(rest, "uses")
	if isCheckingClause(rest) || (host && isCheckingClause(using)) {
		return ast.InlineRule{}, errAt(path, it.Line, diag.CodeOwnership, "rule declaration requires a host function, not a checking case")
	}
	if !host {
		return ast.InlineRule{}, errAt(path, it.Line, diag.CodeSyntax, "expected 'uses' after rule name")
	}
	ref, with, args, qual, grounds, tail, err := parseUsingClause(using, path, it.at())
	if err != nil {
		return ast.InlineRule{}, err
	}
	if qual != nil || isLevelClause(tail) {
		return ast.InlineRule{}, errAt(path, it.Line, diag.CodeOwnership, "qualified and level belong to a case binding, not a rule declaration")
	}
	if strings.TrimSpace(tail) != "" {
		return ast.InlineRule{}, errAt(path, it.Line, diag.CodeTrailingText, "unexpected trailing text: %q", tail)
	}
	if err := rejectChildren(it, path); err != nil {
		return ast.InlineRule{}, err
	}
	r := ast.InlineRule{Name: name, Using: &ref, With: with, Args: args, Grounds: grounds, Line: it.Line, NameSpan: nameSpan}
	r.Col, r.EndLine, r.EndCol = stmtPos(it)
	return r, nil
}
