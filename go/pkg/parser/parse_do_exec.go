//ff:func feature=tango type=parser control=sequence
//ff:what parseDoExec — parse "FUNC_REF [once] [with {…}] [into {name: ctx["k"], …}] [when CASE_REF [certainty_clause] | unless CASE_REF]"
package parser

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// parseDoExec parses do_edge (the "do" keyword already consumed by the caller):
// "do F [once] [with {name: value, …}] [into {name: ctx["key"], …}] [when `X` [gate] |
// unless `X`]" (parseDoCond). Without a condition the do is unconditional;
// unless negates the condition and takes no gate. once
// comes right after the function ref; the with clause carries named arguments
// (parseDoWith) and the into clause the outputs (parseDoInto); a block
// without its keyword is TGP-019 (bareBlock).
func parseDoExec(rest string, at textAt, path string) (ast.Exec, bool, error) {
	ref, rest, ok := parseRefAt(rest, at)
	if !ok {
		return ast.Exec{}, true, errAt(path, at.line, diag.CodeSyntax, "expected function reference after 'do'")
	}
	rest, once := takeKeyword(rest, "once")
	if err := bareBlock(rest, path, at.line); err != nil {
		return ast.Exec{}, true, err
	}
	args, rest, err := parseDoWith(rest, at, path)
	if err != nil {
		return ast.Exec{}, true, err
	}
	if err := bareBlock(rest, path, at.line); err != nil {
		return ast.Exec{}, true, err
	}
	outs, rest, err := parseDoInto(rest, at, path)
	if err != nil {
		return ast.Exec{}, true, err
	}
	cond, unless, cert, err := parseDoCond(rest, at, path)
	if err != nil {
		return ast.Exec{}, true, err
	}
	return ast.Exec{Kind: ast.DoExec, Func: &ref, Args: args, Outputs: outs, Node: cond.Name, NodeAlias: cond.Alias, Unless: unless, Once: once, Certainty: cert, Line: at.line, CondSpan: cond.Span}, true, nil
}
